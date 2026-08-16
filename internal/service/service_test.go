package service_test

import (
	"sync"
	"testing"

	"bridge-inspection-service/internal/model"
	"bridge-inspection-service/internal/service"
	"bridge-inspection-service/internal/store"
)

func setupService() *service.Service {
	memStore := store.NewMemoryStore()
	return service.NewService(memStore)
}

func TestDiseaseLifecycle(t *testing.T) {
	svc := setupService()

	// 登记伸缩缝
	joint, err := svc.RegisterJoint("bridge-001", "北侧第3跨")
	if err != nil {
		t.Fatalf("登记伸缩缝失败: %v", err)
	}

	// 创建高风险病害
	disease, err := svc.CreateDisease(joint.ID, "bridge-001", model.RiskLevelHigh, "严重裂缝")
	if err != nil {
		t.Fatalf("创建病害失败: %v", err)
	}
	if disease.Status != model.DiseaseStatusOpen {
		t.Errorf("初始状态应为 open，实际为 %s", disease.Status)
	}

	// 高风险病害未派单不能复验
	_, err = svc.ReviewDisease(disease.ID, model.ReviewResultPass, "未派单")
	if err != service.ErrHighRiskNeedsOrder {
		t.Errorf("期望错误 ErrHighRiskNeedsOrder，实际: %v", err)
	}

	// 维修派单
	order, err := svc.CreateRepairOrder(disease.ID, "维修班组A")
	if err != nil {
		t.Fatalf("派单失败: %v", err)
	}
	if order.Status != model.RepairOrderStatusOngoing {
		t.Errorf("维修单状态应为 ongoing，实际为 %s", order.Status)
	}

	// 检查病害状态变为 processing
	diseases, err := svc.GetOpenDiseasesByBridge("bridge-001")
	if err != nil {
		t.Fatalf("获取病害失败: %v", err)
	}
	if len(diseases) != 1 || diseases[0].Status != model.DiseaseStatusProcessing {
		t.Errorf("病害状态应为 processing，实际列表: %+v", diseases)
	}

	// 复验合格关闭
	review, err := svc.ReviewDisease(diseases[0].ID, model.ReviewResultPass, "修复合格")
	if err != nil {
		t.Fatalf("复验失败: %v", err)
	}
	if review.Result != model.ReviewResultPass {
		t.Errorf("复验结果错误")
	}

	// 已关闭病害不能重复关闭
	_, err = svc.ReviewDisease(diseases[0].ID, model.ReviewResultPass, "重复关闭")
	if err != service.ErrDiseaseClosed {
		t.Errorf("期望错误 ErrDiseaseClosed，实际: %v", err)
	}

	// 已关闭病害不能重复派单
	_, err = svc.CreateRepairOrder(diseases[0].ID, "维修班组B")
	if err != service.ErrDiseaseClosed {
		t.Errorf("期望错误 ErrDiseaseClosed，实际: %v", err)
	}
}

func TestConcurrentDuplicateOngoingOrder(t *testing.T) {
	svc := setupService()
	joint, _ := svc.RegisterJoint("bridge-concurrent", "北侧")
	disease, _ := svc.CreateDisease(joint.ID, joint.BridgeID, model.RiskLevelHigh, "伸缩异常")

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, assignee := range []string{"班组A", "班组B"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			_, err := svc.CreateRepairOrder(disease.ID, name)
			errs <- err
		}(assignee)
	}
	wg.Wait()
	close(errs)

	successes := 0
	conflicts := 0
	for err := range errs {
		switch err {
		case nil:
			successes++
		case service.ErrOngoingOrderExists:
			conflicts++
		default:
			t.Fatalf("并发派单返回意外错误: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("并发派单应一次成功一次冲突，实际 success=%d conflict=%d", successes, conflicts)
	}
}

func TestDuplicateOngoingOrder(t *testing.T) {
	svc := setupService()
	joint, _ := svc.RegisterJoint("bridge-002", "南侧第1跨")
	disease, _ := svc.CreateDisease(joint.ID, "bridge-002", model.RiskLevelMedium, "轻微破损")

	// 第一次派单成功
	_, err := svc.CreateRepairOrder(disease.ID, "班组X")
	if err != nil {
		t.Fatalf("首次派单失败: %v", err)
	}

	// 第二次派单应失败
	_, err = svc.CreateRepairOrder(disease.ID, "班组Y")
	if err != service.ErrOngoingOrderExists {
		t.Errorf("期望错误 ErrOngoingOrderExists，实际: %v", err)
	}
}

func TestReviewFailKeepsStatus(t *testing.T) {
	svc := setupService()
	joint, _ := svc.RegisterJoint("bridge-003", "东侧第5跨")
	disease, _ := svc.CreateDisease(joint.ID, "bridge-003", model.RiskLevelLow, "表面裂纹")

	// 派单
	_, err := svc.CreateRepairOrder(disease.ID, "班组Z")
	if err != nil {
		t.Fatalf("派单失败: %v", err)
	}

	// 复验失败
	_, err = svc.ReviewDisease(disease.ID, model.ReviewResultFail, "未达标")
	if err != nil {
		t.Fatalf("复验失败出错: %v", err)
	}

	// 检查病害状态仍为 processing
	diseases, _ := svc.GetOpenDiseasesByBridge("bridge-003")
	if len(diseases) != 1 || diseases[0].Status != model.DiseaseStatusProcessing {
		t.Errorf("复验失败后状态应为 processing，实际: %+v", diseases)
	}

	// 再次复验合格
	_, err = svc.ReviewDisease(disease.ID, model.ReviewResultPass, "修复合格")
	if err != nil {
		t.Fatalf("再次复验失败: %v", err)
	}
	diseases, _ = svc.GetOpenDiseasesByBridge("bridge-003")
	if len(diseases) != 0 {
		t.Errorf("关闭后不应有未关闭病害，实际: %+v", diseases)
	}
}

func TestRiskSummary(t *testing.T) {
	svc := setupService()
	joint, _ := svc.RegisterJoint("bridge-004", "西侧第2跨")

	// 创建低风险病害
	d1, _ := svc.CreateDisease(joint.ID, "bridge-004", model.RiskLevelLow, "小坑")
	// 创建高风险病害
	d2, _ := svc.CreateDisease(joint.ID, "bridge-004", model.RiskLevelHigh, "断裂风险")

	// 风险摘要应为高
	summary, err := svc.GetRiskSummary("bridge-004")
	if err != nil {
		t.Fatalf("获取风险摘要失败: %v", err)
	}
	if summary != model.RiskLevelHigh {
		t.Errorf("风险摘要应为高，实际: %s", summary)
	}

	// 关闭高风险病害
	_, _ = svc.CreateRepairOrder(d2.ID, "班组H")
	_, _ = svc.ReviewDisease(d2.ID, model.ReviewResultPass, "修复")

	// 风险摘要应为低
	summary, _ = svc.GetRiskSummary("bridge-004")
	if summary != model.RiskLevelLow {
		t.Errorf("风险摘要应为低，实际: %s", summary)
	}

	// 关闭低风险病害
	_, _ = svc.CreateRepairOrder(d1.ID, "班组L")
	_, _ = svc.ReviewDisease(d1.ID, model.ReviewResultPass, "修复")

	// 无未关闭病害，摘要应为无
	summary, _ = svc.GetRiskSummary("bridge-004")
	if summary != "无" {
		t.Errorf("风险摘要应为无，实际: %s", summary)
	}
}

func TestPassingReviewCompletesOngoingOrder(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := service.NewService(memStore)
	joint, _ := svc.RegisterJoint("bridge-order", "南侧")
	disease, _ := svc.CreateDisease(joint.ID, joint.BridgeID, model.RiskLevelHigh, "严重错台")
	order, err := svc.CreateRepairOrder(disease.ID, "维修班组")
	if err != nil {
		t.Fatalf("派单失败: %v", err)
	}
	if _, err := svc.ReviewDisease(disease.ID, model.ReviewResultPass, "复验合格"); err != nil {
		t.Fatalf("复验失败: %v", err)
	}
	orders, err := memStore.ListRepairOrdersByDisease(disease.ID)
	if err != nil {
		t.Fatalf("查询维修单失败: %v", err)
	}
	if len(orders) != 1 || orders[0].ID != order.ID || orders[0].Status != model.RepairOrderStatusCompleted {
		t.Fatalf("通过复验后维修单应完成，实际: %+v", orders)
	}
}

func TestFailingReviewKeepsOrderOngoing(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := service.NewService(memStore)
	joint, _ := svc.RegisterJoint("bridge-fail", "北侧")
	disease, _ := svc.CreateDisease(joint.ID, joint.BridgeID, model.RiskLevelHigh, "严重错台")
	order, err := svc.CreateRepairOrder(disease.ID, "维修班组")
	if err != nil {
		t.Fatalf("派单失败: %v", err)
	}

	// 复验失败：病害与维修单均应保持进行中
	if _, err := svc.ReviewDisease(disease.ID, model.ReviewResultFail, "未达标"); err != nil {
		t.Fatalf("复验失败出错: %v", err)
	}

	diseases, _ := svc.GetOpenDiseasesByBridge(joint.BridgeID)
	if len(diseases) != 1 || diseases[0].Status != model.DiseaseStatusProcessing {
		t.Fatalf("复验失败后病害应仍为 processing，实际: %+v", diseases)
	}

	orders, err := memStore.ListRepairOrdersByDisease(disease.ID)
	if err != nil {
		t.Fatalf("查询维修单失败: %v", err)
	}
	if len(orders) != 1 || orders[0].ID != order.ID || orders[0].Status != model.RepairOrderStatusOngoing {
		t.Fatalf("复验失败后维修单应仍为 ongoing，实际: %+v", orders)
	}

	// 随后复验合格：病害关闭、维修单完成，形成闭环
	if _, err := svc.ReviewDisease(disease.ID, model.ReviewResultPass, "修复合格"); err != nil {
		t.Fatalf("再次复验出错: %v", err)
	}
	orders, _ = memStore.ListRepairOrdersByDisease(disease.ID)
	if len(orders) != 1 || orders[0].Status != model.RepairOrderStatusCompleted {
		t.Fatalf("通过复验后维修单应完成，实际: %+v", orders)
	}
}

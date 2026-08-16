package service

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"bridge-inspection-service/internal/model"
	"bridge-inspection-service/internal/store"
)

var (
	ErrDiseaseClosed       = errors.New("病害已关闭，不能重复操作")
	ErrOngoingOrderExists  = errors.New("该病害已有进行中的维修单")
	ErrHighRiskNeedsOrder  = errors.New("高风险病害必须关联维修单后方可复验关闭")
	ErrInvalidReviewResult = errors.New("复验结果必须为 pass 或 fail")
	ErrJointNotFound       = store.ErrJointNotFound
	ErrDiseaseNotFound     = store.ErrDiseaseNotFound
)

// Service 业务服务层
type Service struct {
	store     store.Store
	mu        sync.Mutex
	idCounter uint64
}

// NewService 创建服务实例
func NewService(s store.Store) *Service {
	return &Service{
		store:     s,
		idCounter: 0,
	}
}

func (s *Service) nextID(prefix string) string {
	n := atomic.AddUint64(&s.idCounter, 1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), n)
}

// RegisterJoint 登记伸缩缝
func (s *Service) RegisterJoint(bridgeID, location string) (model.Joint, error) {
	joint := model.Joint{
		ID:       s.nextID("joint"),
		BridgeID: bridgeID,
		Location: location,
	}
	if err := s.store.CreateJoint(joint); err != nil {
		return model.Joint{}, err
	}
	return joint, nil
}

// SubmitInspection 提交巡检记录
func (s *Service) SubmitInspection(jointID, inspector, note string) (model.InspectionRecord, error) {
	// 验证 joint 存在
	if _, err := s.store.GetJoint(jointID); err != nil {
		return model.InspectionRecord{}, ErrJointNotFound
	}
	record := model.InspectionRecord{
		ID:        s.nextID("insp"),
		JointID:   jointID,
		Inspector: inspector,
		Time:      time.Now().Format(time.RFC3339),
		Note:      note,
	}
	if err := s.store.CreateInspection(record); err != nil {
		return model.InspectionRecord{}, err
	}
	return record, nil
}

// CreateDisease 创建病害
func (s *Service) CreateDisease(jointID, bridgeID, level, description string) (model.Disease, error) {
	// 验证 joint 存在且属于该桥
	joint, err := s.store.GetJoint(jointID)
	if err != nil {
		return model.Disease{}, ErrJointNotFound
	}
	if joint.BridgeID != bridgeID {
		return model.Disease{}, errors.New("伸缩缝不属于指定桥梁")
	}
	// 验证风险等级合法
	if level != model.RiskLevelLow && level != model.RiskLevelMedium && level != model.RiskLevelHigh {
		return model.Disease{}, errors.New("无效的风险等级")
	}
	disease := model.Disease{
		ID:          s.nextID("disease"),
		JointID:     jointID,
		BridgeID:    bridgeID,
		Level:       level,
		Description: description,
		Status:      model.DiseaseStatusOpen,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	if err := s.store.CreateDisease(disease); err != nil {
		return model.Disease{}, err
	}
	return disease, nil
}

// CreateRepairOrder 维修派单
func (s *Service) CreateRepairOrder(diseaseID, assignee string) (model.RepairOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	disease, err := s.store.GetDisease(diseaseID)
	if err != nil {
		return model.RepairOrder{}, ErrDiseaseNotFound
	}
	if disease.Status == model.DiseaseStatusClosed {
		return model.RepairOrder{}, ErrDiseaseClosed
	}

	// 检查是否已有进行中的维修单
	orders, err := s.store.ListRepairOrdersByDisease(diseaseID)
	if err != nil {
		return model.RepairOrder{}, err
	}
	for _, o := range orders {
		if o.Status == model.RepairOrderStatusOngoing {
			return model.RepairOrder{}, ErrOngoingOrderExists
		}
	}

	// 创建维修单
	order := model.RepairOrder{
		ID:        s.nextID("order"),
		DiseaseID: diseaseID,
		Assignee:  assignee,
		Status:    model.RepairOrderStatusOngoing,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	if err := s.store.CreateRepairOrder(order); err != nil {
		return model.RepairOrder{}, err
	}

	// 更新病害状态为 processing（若原为 open）
	if disease.Status == model.DiseaseStatusOpen {
		disease.Status = model.DiseaseStatusProcessing
		if err := s.store.UpdateDisease(disease); err != nil {
			return model.RepairOrder{}, err
		}
	}
	return order, nil
}

// ReviewDisease 复验关闭
func (s *Service) ReviewDisease(diseaseID, result, note string) (model.Review, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	disease, err := s.store.GetDisease(diseaseID)
	if err != nil {
		return model.Review{}, ErrDiseaseNotFound
	}
	if disease.Status == model.DiseaseStatusClosed {
		return model.Review{}, ErrDiseaseClosed
	}
	if result != model.ReviewResultPass && result != model.ReviewResultFail {
		return model.Review{}, ErrInvalidReviewResult
	}

	// 高风险病害必须关联维修单
	if disease.Level == model.RiskLevelHigh {
		orders, err := s.store.ListRepairOrdersByDisease(diseaseID)
		if err != nil {
			return model.Review{}, err
		}
		if len(orders) == 0 {
			return model.Review{}, ErrHighRiskNeedsOrder
		}
	}

	// 创建复验记录
	review := model.Review{
		ID:         s.nextID("review"),
		DiseaseID:  diseaseID,
		Result:     result,
		ReviewedAt: time.Now().Format(time.RFC3339),
		Note:       note,
	}
	if err := s.store.CreateReview(review); err != nil {
		return model.Review{}, err
	}

	if result == model.ReviewResultPass {
		// 更新病害状态为 closed
		disease.Status = model.DiseaseStatusClosed
		if err := s.store.UpdateDisease(disease); err != nil {
			return model.Review{}, err
		}

		// 闭环关联状态同步：病害关闭时，将该病害下所有进行中的维修单
		// 置为已完成，否则病害已关闭而维修单仍为 ongoing，会被后台
		// 当作在办任务。
		orders, err := s.store.ListRepairOrdersByDisease(diseaseID)
		if err != nil {
			return model.Review{}, err
		}
		for _, o := range orders {
			if o.Status != model.RepairOrderStatusOngoing {
				continue
			}
			o.Status = model.RepairOrderStatusCompleted
			if err := s.store.UpdateRepairOrder(o); err != nil {
				return model.Review{}, err
			}
		}
	}
	// 若 result == fail，则病害与维修单状态均保持不变（维修单仍为 ongoing，等待返修）
	return review, nil
}

// GetOpenDiseasesByBridge 按桥梁查询未关闭病害
func (s *Service) GetOpenDiseasesByBridge(bridgeID string) ([]model.Disease, error) {
	all, err := s.store.ListDiseasesByBridge(bridgeID)
	if err != nil {
		return nil, err
	}
	var open []model.Disease
	for _, d := range all {
		if d.Status != model.DiseaseStatusClosed {
			open = append(open, d)
		}
	}
	return open, nil
}

// GetRiskSummary 按桥梁返回未关闭病害的最高风险等级
func (s *Service) GetRiskSummary(bridgeID string) (string, error) {
	diseases, err := s.GetOpenDiseasesByBridge(bridgeID)
	if err != nil {
		return "", err
	}
	if len(diseases) == 0 {
		return "无", nil
	}
	maxLevel := 0
	for _, d := range diseases {
		switch d.Level {
		case model.RiskLevelLow:
			if maxLevel < 1 {
				maxLevel = 1
			}
		case model.RiskLevelMedium:
			if maxLevel < 2 {
				maxLevel = 2
			}
		case model.RiskLevelHigh:
			if maxLevel < 3 {
				maxLevel = 3
			}
		}
	}
	switch maxLevel {
	case 1:
		return model.RiskLevelLow, nil
	case 2:
		return model.RiskLevelMedium, nil
	case 3:
		return model.RiskLevelHigh, nil
	default:
		return "无", nil
	}
}

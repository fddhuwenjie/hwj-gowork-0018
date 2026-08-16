package store

import (
	"errors"
	"sync"

	"bridge-inspection-service/internal/model"
)

var (
	ErrJointNotFound   = errors.New("伸缩缝不存在")
	ErrDiseaseNotFound = errors.New("病害不存在")
	ErrOrderNotFound   = errors.New("维修单不存在")
)

// Store 内存存储接口
type Store interface {
	CreateJoint(joint model.Joint) error
	GetJoint(id string) (model.Joint, error)

	CreateInspection(record model.InspectionRecord) error

	CreateDisease(disease model.Disease) error
	GetDisease(id string) (model.Disease, error)
	UpdateDisease(disease model.Disease) error
	ListDiseasesByBridge(bridgeID string) ([]model.Disease, error)

	CreateRepairOrder(order model.RepairOrder) error
	ListRepairOrdersByDisease(diseaseID string) ([]model.RepairOrder, error)
	UpdateRepairOrder(order model.RepairOrder) error

	CreateReview(review model.Review) error
}

// MemoryStore 线程安全的内存存储实现
type MemoryStore struct {
	mu         sync.RWMutex
	joints     map[string]model.Joint
	inspections map[string]model.InspectionRecord
	diseases   map[string]model.Disease
	orders     map[string]model.RepairOrder
	reviews    map[string]model.Review
}

// NewMemoryStore 创建新的内存存储实例
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		joints:     make(map[string]model.Joint),
		inspections: make(map[string]model.InspectionRecord),
		diseases:   make(map[string]model.Disease),
		orders:     make(map[string]model.RepairOrder),
		reviews:    make(map[string]model.Review),
	}
}

func (s *MemoryStore) CreateJoint(joint model.Joint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.joints[joint.ID] = joint
	return nil
}

func (s *MemoryStore) GetJoint(id string) (model.Joint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	joint, ok := s.joints[id]
	if !ok {
		return model.Joint{}, ErrJointNotFound
	}
	return joint, nil
}

func (s *MemoryStore) CreateInspection(record model.InspectionRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inspections[record.ID] = record
	return nil
}

func (s *MemoryStore) CreateDisease(disease model.Disease) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.diseases[disease.ID] = disease
	return nil
}

func (s *MemoryStore) GetDisease(id string) (model.Disease, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	disease, ok := s.diseases[id]
	if !ok {
		return model.Disease{}, ErrDiseaseNotFound
	}
	return disease, nil
}

func (s *MemoryStore) UpdateDisease(disease model.Disease) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.diseases[disease.ID]; !ok {
		return ErrDiseaseNotFound
	}
	s.diseases[disease.ID] = disease
	return nil
}

func (s *MemoryStore) ListDiseasesByBridge(bridgeID string) ([]model.Disease, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var diseases []model.Disease
	for _, d := range s.diseases {
		if d.BridgeID == bridgeID {
			diseases = append(diseases, d)
		}
	}
	return diseases, nil
}

func (s *MemoryStore) CreateRepairOrder(order model.RepairOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders[order.ID] = order
	return nil
}

func (s *MemoryStore) ListRepairOrdersByDisease(diseaseID string) ([]model.RepairOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var orders []model.RepairOrder
	for _, o := range s.orders {
		if o.DiseaseID == diseaseID {
			orders = append(orders, o)
		}
	}
	return orders, nil
}

func (s *MemoryStore) UpdateRepairOrder(order model.RepairOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orders[order.ID]; !ok {
		return ErrOrderNotFound
	}
	s.orders[order.ID] = order
	return nil
}

func (s *MemoryStore) CreateReview(review model.Review) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reviews[review.ID] = review
	return nil
}

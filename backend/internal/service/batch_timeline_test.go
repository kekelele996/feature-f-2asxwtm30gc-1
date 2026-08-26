package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"sterile-packaging-release-control/backend/internal/constants"
	"sterile-packaging-release-control/backend/internal/dto"
	"sterile-packaging-release-control/backend/internal/model"
	"sterile-packaging-release-control/backend/internal/repository"
)

type stubBatchRepo struct {
	batch *model.ProductionBatch
	err   error
}

func (r *stubBatchRepo) List(context.Context, repository.BatchFilter) ([]model.ProductionBatch, int64, error) {
	return nil, 0, nil
}
func (r *stubBatchRepo) Find(context.Context, uint) (*model.ProductionBatch, error) {
	return r.batch, r.err
}
func (r *stubBatchRepo) FindForUpdate(context.Context, uint) (*model.ProductionBatch, error) {
	return r.batch, r.err
}
func (r *stubBatchRepo) FindByNumber(context.Context, string) (*model.ProductionBatch, error) {
	return nil, gorm.ErrRecordNotFound
}
func (r *stubBatchRepo) Create(context.Context, *model.ProductionBatch) error  { return nil }
func (r *stubBatchRepo) Save(context.Context, *model.ProductionBatch) error    { return nil }
func (r *stubBatchRepo) Overview(context.Context) (*dto.QualityOverview, error) { return nil, nil }

type stubLineRepo struct{}

func (r *stubLineRepo) List(context.Context, dto.PageQuery) ([]model.PackagingLine, int64, error) {
	return nil, 0, nil
}
func (r *stubLineRepo) Find(context.Context, uint) (*model.PackagingLine, error) {
	return &model.PackagingLine{}, nil
}
func (r *stubLineRepo) FindForUpdate(context.Context, uint) (*model.PackagingLine, error) {
	return &model.PackagingLine{Active: true, EquipmentStatus: "ready"}, nil
}
func (r *stubLineRepo) FindByCode(context.Context, string) (*model.PackagingLine, error) {
	return nil, gorm.ErrRecordNotFound
}
func (r *stubLineRepo) Create(context.Context, *model.PackagingLine) error { return nil }
func (r *stubLineRepo) Save(context.Context, *model.PackagingLine) error   { return nil }
func (r *stubLineRepo) CountActiveBatches(context.Context, uint) (int64, error) {
	return 0, nil
}

type stubInspectionRepo struct {
	ids []uint
	err error
}

func (r *stubInspectionRepo) List(context.Context, repository.InspectionFilter) ([]model.InspectionSample, int64, error) {
	return nil, 0, nil
}
func (r *stubInspectionRepo) Find(context.Context, uint) (*model.InspectionSample, error) {
	return nil, nil
}
func (r *stubInspectionRepo) FindForUpdate(context.Context, uint) (*model.InspectionSample, error) {
	return nil, nil
}
func (r *stubInspectionRepo) FindByCode(context.Context, string) (*model.InspectionSample, error) {
	return nil, gorm.ErrRecordNotFound
}
func (r *stubInspectionRepo) Create(context.Context, *model.InspectionSample) error { return nil }
func (r *stubInspectionRepo) Save(context.Context, *model.InspectionSample) error   { return nil }
func (r *stubInspectionRepo) CountByResult(context.Context, uint, string) (int64, error) {
	return 0, nil
}
func (r *stubInspectionRepo) CountIncomplete(context.Context, uint) (int64, error) { return 0, nil }
func (r *stubInspectionRepo) FindIDsByBatch(context.Context, uint) ([]uint, error) {
	return r.ids, r.err
}

type stubAuditService struct {
	events       []model.AuditLog
	err          error
	batchIDArg   uint
	inspectIDsArg []uint
}

func (s *stubAuditService) Record(context.Context, Actor, string, string, uint, any, any) error {
	return nil
}
func (s *stubAuditService) List(context.Context, repository.AuditFilter) (dto.PageResult[model.AuditLog], error) {
	return dto.PageResult[model.AuditLog]{}, nil
}
func (s *stubAuditService) ListTimeline(_ context.Context, batchID uint, inspectionIDs []uint) ([]model.AuditLog, error) {
	s.batchIDArg = batchID
	s.inspectIDsArg = inspectionIDs
	return s.events, s.err
}

func TestTimelineReturnsEventsChronologically(t *testing.T) {
	batch := &model.ProductionBatch{Base: model.Base{ID: 1}, BatchNo: "BATCH-001", Status: constants.BatchStatusRunning}
	inspectionIDs := []uint{10, 11}
	now := time.Now()
	events := []model.AuditLog{
		{ID: 1, CreatedAt: now.Add(2 * time.Minute), Action: "batch.transitioned", EntityType: "ProductionBatch", EntityID: 1, RequestID: "req-2", ActorName: "张三"},
		{ID: 2, CreatedAt: now, Action: "batch.created", EntityType: "ProductionBatch", EntityID: 1, RequestID: "req-1", ActorName: "李四"},
		{ID: 3, CreatedAt: now.Add(3 * time.Minute), Action: "inspection.completed", EntityType: "InspectionSample", EntityID: 10, RequestID: "req-3", ActorName: "王五"},
	}
	audit := &stubAuditService{events: events}
	svc := NewBatchService(
		&stubBatchRepo{batch: batch},
		&stubLineRepo{},
		&stubInspectionRepo{ids: inspectionIDs},
		audit,
		&trackingTransactor{},
	)
	result, err := svc.Timeline(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("expected 3 events, got %d", len(result))
	}
	if audit.batchIDArg != 1 {
		t.Errorf("expected batchID 1, got %d", audit.batchIDArg)
	}
	if len(audit.inspectIDsArg) != 2 || audit.inspectIDsArg[0] != 10 || audit.inspectIDsArg[1] != 11 {
		t.Errorf("expected inspection IDs [10, 11], got %v", audit.inspectIDsArg)
	}
	if result[0].Action != "batch.created" {
		t.Errorf("expected first event to be batch.created, got %s", result[0].Action)
	}
	if result[2].Action != "inspection.completed" {
		t.Errorf("expected last event to be inspection.completed, got %s", result[2].Action)
	}
}

func TestTimelinePropagatesBatchNotFound(t *testing.T) {
	audit := &stubAuditService{}
	svc := NewBatchService(
		&stubBatchRepo{batch: nil, err: gorm.ErrRecordNotFound},
		&stubLineRepo{},
		&stubInspectionRepo{},
		audit,
		&trackingTransactor{},
	)
	_, err := svc.Timeline(context.Background(), 999)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected record not found, got %v", err)
	}
}

func TestTimelinePropagatesInspectionLookupError(t *testing.T) {
	batch := &model.ProductionBatch{Base: model.Base{ID: 1}, BatchNo: "BATCH-002"}
	inspectionErr := errors.New("database unavailable")
	audit := &stubAuditService{}
	svc := NewBatchService(
		&stubBatchRepo{batch: batch},
		&stubLineRepo{},
		&stubInspectionRepo{err: inspectionErr},
		audit,
		&trackingTransactor{},
	)
	_, err := svc.Timeline(context.Background(), 1)
	if !errors.Is(err, inspectionErr) {
		t.Fatalf("expected inspection error, got %v", err)
	}
}

func TestTimelineWithNoInspections(t *testing.T) {
	batch := &model.ProductionBatch{Base: model.Base{ID: 2}, BatchNo: "BATCH-003"}
	now := time.Now()
	events := []model.AuditLog{
		{ID: 5, CreatedAt: now, Action: "batch.created", EntityType: "ProductionBatch", EntityID: 2, RequestID: "req-10", ActorName: "赵六"},
	}
	audit := &stubAuditService{events: events}
	svc := NewBatchService(
		&stubBatchRepo{batch: batch},
		&stubLineRepo{},
		&stubInspectionRepo{ids: []uint{}},
		audit,
		&trackingTransactor{},
	)
	result, err := svc.Timeline(context.Background(), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 event, got %d", len(result))
	}
	if len(audit.inspectIDsArg) != 0 {
		t.Errorf("expected empty inspection IDs, got %v", audit.inspectIDsArg)
	}
}

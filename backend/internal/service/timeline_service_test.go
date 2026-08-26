package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"sterile-packaging-release-control/backend/internal/constants"
	"sterile-packaging-release-control/backend/internal/dto"
	"sterile-packaging-release-control/backend/internal/model"
	"sterile-packaging-release-control/backend/internal/repository"
)

type stubTimelineBatchRepo struct {
	batch *model.ProductionBatch
	err   error
}

func (r *stubTimelineBatchRepo) List(context.Context, repository.BatchFilter) ([]model.ProductionBatch, int64, error) {
	return nil, 0, nil
}
func (r *stubTimelineBatchRepo) Find(context.Context, uint) (*model.ProductionBatch, error) {
	return r.batch, r.err
}
func (r *stubTimelineBatchRepo) FindForUpdate(context.Context, uint) (*model.ProductionBatch, error) {
	return nil, errors.New("unused")
}
func (r *stubTimelineBatchRepo) FindByNumber(context.Context, string) (*model.ProductionBatch, error) {
	return nil, gorm.ErrRecordNotFound
}
func (r *stubTimelineBatchRepo) Create(context.Context, *model.ProductionBatch) error { return nil }
func (r *stubTimelineBatchRepo) Save(context.Context, *model.ProductionBatch) error   { return nil }
func (r *stubTimelineBatchRepo) Overview(context.Context) (*dto.QualityOverview, error) {
	return nil, nil
}

type stubTimelineAuditRepo struct {
	logs         []model.AuditLog
	err          error
	gotBatchID   uint
	gotSampleIDs []uint
}

func (r *stubTimelineAuditRepo) Create(context.Context, *model.AuditLog) error { return nil }
func (r *stubTimelineAuditRepo) List(context.Context, repository.AuditFilter) ([]model.AuditLog, int64, error) {
	return nil, 0, nil
}
func (r *stubTimelineAuditRepo) FindByRequestID(context.Context, string) ([]model.AuditLog, error) {
	return nil, nil
}
func (r *stubTimelineAuditRepo) FindTimeline(_ context.Context, batchID uint, sampleIDs []uint) ([]model.AuditLog, error) {
	r.gotBatchID = batchID
	r.gotSampleIDs = append([]uint(nil), sampleIDs...)
	return r.logs, r.err
}

func timelineJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func timelineTestBatch() *model.ProductionBatch {
	return &model.ProductionBatch{
		Base:   model.Base{ID: 5},
		BatchNo: "B-TL-01",
		Status: constants.BatchStatusReleased,
		Inspections: []model.InspectionSample{
			{Base: model.Base{ID: 10}},
			{Base: model.Base{ID: 11}},
		},
	}
}

func TestTimelineAggregatesEventsChronologically(t *testing.T) {
	t1 := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	t2 := t1.Add(2 * time.Hour)
	t3 := t1.Add(4 * time.Hour)
	logs := []model.AuditLog{
		{
			ID: 30, CreatedAt: t3, RequestID: "req-3", ActorID: 3, ActorName: "放行审批员",
			Action: "release.decided", EntityType: "ProductionBatch", EntityID: 5,
			BeforeState: timelineJSON(t, map[string]any{"status": "running"}),
			AfterState:  timelineJSON(t, map[string]any{"status": "released"}),
		},
		{
			ID: 20, CreatedAt: t2, RequestID: "req-2", ActorID: 2, ActorName: "检验员",
			Action: "inspection.completed", EntityType: "InspectionSample", EntityID: 10,
			BeforeState: timelineJSON(t, map[string]any{"sampleCode": "S-TL-10", "result": "pending", "retestStatus": "none"}),
			AfterState:  timelineJSON(t, map[string]any{"sampleCode": "S-TL-10", "result": "pass", "retestStatus": "none"}),
		},
		{
			ID: 10, CreatedAt: t1, RequestID: "req-1", ActorID: 1, ActorName: "操作员",
			Action: "batch.created", EntityType: "ProductionBatch", EntityID: 5,
			BeforeState: "null",
			AfterState:  timelineJSON(t, map[string]any{"status": "draft"}),
		},
	}
	auditRepo := &stubTimelineAuditRepo{logs: logs}
	svc := NewTimelineService(&stubTimelineBatchRepo{batch: timelineTestBatch()}, auditRepo)

	timeline, err := svc.GetBatchTimeline(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetBatchTimeline returned error: %v", err)
	}
	if timeline.BatchID != 5 || timeline.BatchNo != "B-TL-01" {
		t.Fatalf("unexpected batch header: %+v", timeline)
	}
	if auditRepo.gotBatchID != 5 {
		t.Fatalf("audit repo got batchID %d, want 5", auditRepo.gotBatchID)
	}
	if len(auditRepo.gotSampleIDs) != 2 || auditRepo.gotSampleIDs[0] != 10 || auditRepo.gotSampleIDs[1] != 11 {
		t.Fatalf("audit repo got sample IDs %v, want [10 11]", auditRepo.gotSampleIDs)
	}
	if len(timeline.Events) != 3 {
		t.Fatalf("got %d events, want 3", len(timeline.Events))
	}
	if timeline.Events[0].ID != 10 || timeline.Events[1].ID != 20 || timeline.Events[2].ID != 30 {
		t.Fatalf("events not sorted ascending: %d %d %d", timeline.Events[0].ID, timeline.Events[1].ID, timeline.Events[2].ID)
	}

	created := timeline.Events[0]
	if created.Category != "batch" || created.Action != "batch.created" {
		t.Fatalf("unexpected created event: %+v", created)
	}
	if created.StatusFrom != "" || created.StatusTo != "draft" {
		t.Fatalf("created status transition = %q -> %q, want '' -> draft", created.StatusFrom, created.StatusTo)
	}
	if created.BeforeState != "" {
		t.Fatalf("before state for creation should be normalized to empty, got %q", created.BeforeState)
	}
	if created.ActorName != "操作员" || created.RequestID != "req-1" {
		t.Fatalf("actor/request not preserved: %+v", created)
	}

	completed := timeline.Events[1]
	if completed.Category != "inspection" {
		t.Fatalf("inspection event category = %q, want inspection", completed.Category)
	}
	if completed.SampleCode != "S-TL-10" || completed.ResultFrom != "pending" || completed.ResultTo != "pass" {
		t.Fatalf("inspection snapshot not extracted: %+v", completed)
	}

	decided := timeline.Events[2]
	if decided.Category != "release" {
		t.Fatalf("release event category = %q, want release", decided.Category)
	}
	if decided.StatusFrom != "running" || decided.StatusTo != "released" {
		t.Fatalf("release status transition = %q -> %q, want running -> released", decided.StatusFrom, decided.StatusTo)
	}
}

func TestTimelinePropagatesMissingBatch(t *testing.T) {
	svc := NewTimelineService(&stubTimelineBatchRepo{err: gorm.ErrRecordNotFound}, &stubTimelineAuditRepo{})
	if _, err := svc.GetBatchTimeline(context.Background(), 99); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("got %v, want gorm.ErrRecordNotFound", err)
	}
}

func TestTimelineWithoutEventsReturnsEmptySlice(t *testing.T) {
	svc := NewTimelineService(&stubTimelineBatchRepo{batch: timelineTestBatch()}, &stubTimelineAuditRepo{})
	timeline, err := svc.GetBatchTimeline(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetBatchTimeline returned error: %v", err)
	}
	if timeline.Events == nil {
		t.Fatal("events should be an empty slice, not nil")
	}
	if len(timeline.Events) != 0 {
		t.Fatalf("got %d events, want 0", len(timeline.Events))
	}
}

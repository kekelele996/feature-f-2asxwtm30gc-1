package service

import (
	"context"
	"testing"
	"time"

	"sterile-packaging-release-control/backend/internal/dto"
	"sterile-packaging-release-control/backend/internal/model"
	"sterile-packaging-release-control/backend/internal/repository"
)

type timelineBatchRepo struct {
	repository.BatchRepository
	batch *model.ProductionBatch
}

func (r timelineBatchRepo) Find(context.Context, uint) (*model.ProductionBatch, error) {
	return r.batch, nil
}

type timelineAuditRepo struct {
	repository.AuditRepository
	logs        []model.AuditLog
	gotBatchID  uint
	gotSampleID []uint
}

func (r *timelineAuditRepo) FindForBatch(_ context.Context, batchID uint, sampleIDs []uint) ([]model.AuditLog, error) {
	r.gotBatchID = batchID
	r.gotSampleID = sampleIDs
	return r.logs, nil
}

func TestBatchTimelineOrdersAndClassifiesEvents(t *testing.T) {
	base := time.Date(2026, 8, 26, 8, 0, 0, 0, time.UTC)
	batch := &model.ProductionBatch{
		BatchNo:     "PKG-A01",
		Inspections: []model.InspectionSample{{Base: model.Base{ID: 11}}, {Base: model.Base{ID: 12}}},
	}
	batch.ID = 5
	auditRepo := &timelineAuditRepo{logs: []model.AuditLog{
		{ID: 1, CreatedAt: base, Action: "batch.created", EntityType: "ProductionBatch", EntityID: 5, ActorName: "operator", RequestID: "req-1", AfterState: `{"status":"draft"}`},
		{ID: 2, CreatedAt: base.Add(time.Minute), Action: "batch.transitioned", EntityType: "ProductionBatch", EntityID: 5, ActorName: "operator", RequestID: "req-2", BeforeState: `{"status":"draft"}`, AfterState: `{"status":"running"}`},
		{ID: 3, CreatedAt: base.Add(2 * time.Minute), Action: "inspection.completed", EntityType: "InspectionSample", EntityID: 11, ActorName: "inspector", RequestID: "req-3", BeforeState: `{"result":"pending","retestStatus":"none"}`, AfterState: `{"result":"fail","retestStatus":"requested"}`},
		{ID: 4, CreatedAt: base.Add(3 * time.Minute), Action: "release.decided", EntityType: "ProductionBatch", EntityID: 5, ActorName: "approver", RequestID: "req-4", BeforeState: `{"status":"running"}`, AfterState: `{"status":"rework"}`},
	}}
	svc := NewBatchTimelineService(timelineBatchRepo{batch: batch}, auditRepo)

	timeline, err := svc.Timeline(context.Background(), 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if auditRepo.gotBatchID != 5 {
		t.Fatalf("expected batch id 5 passed to repo, got %d", auditRepo.gotBatchID)
	}
	if len(auditRepo.gotSampleID) != 2 {
		t.Fatalf("expected 2 sample ids scoped, got %v", auditRepo.gotSampleID)
	}
	if timeline.BatchNo != "PKG-A01" {
		t.Fatalf("expected batch no PKG-A01, got %q", timeline.BatchNo)
	}
	if len(timeline.Events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(timeline.Events))
	}

	for i := 1; i < len(timeline.Events); i++ {
		if timeline.Events[i].OccurredAt.Before(timeline.Events[i-1].OccurredAt) {
			t.Fatalf("events are not sorted ascending at index %d", i)
		}
	}

	cases := []struct {
		event    dto.TimelineEvent
		category string
		from     string
		to       string
	}{
		{timeline.Events[0], "production", "", "draft"},
		{timeline.Events[1], "production", "draft", "running"},
		{timeline.Events[2], "inspection", "pending", "fail/requested"},
		{timeline.Events[3], "release", "running", "rework"},
	}
	for i, tc := range cases {
		if tc.event.Category != tc.category {
			t.Fatalf("event %d category = %q, want %q", i, tc.event.Category, tc.category)
		}
		if tc.event.FromStatus != tc.from {
			t.Fatalf("event %d from = %q, want %q", i, tc.event.FromStatus, tc.from)
		}
		if tc.event.ToStatus != tc.to {
			t.Fatalf("event %d to = %q, want %q", i, tc.event.ToStatus, tc.to)
		}
	}
}

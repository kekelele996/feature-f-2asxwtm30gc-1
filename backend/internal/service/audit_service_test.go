package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"sterile-packaging-release-control/backend/internal/model"
	"sterile-packaging-release-control/backend/internal/repository"
)

type stubAuditRepository struct {
	logs []model.AuditLog
	err  error
	got  uint
}

func (r *stubAuditRepository) Create(context.Context, *model.AuditLog) error { return nil }
func (r *stubAuditRepository) List(context.Context, repository.AuditFilter) ([]model.AuditLog, int64, error) {
	return nil, 0, nil
}
func (r *stubAuditRepository) FindByRequestID(context.Context, string) ([]model.AuditLog, error) {
	return nil, nil
}
func (r *stubAuditRepository) ListForBatch(_ context.Context, batchID uint) ([]model.AuditLog, error) {
	r.got = batchID
	return r.logs, r.err
}

func TestBatchTimelineMapsAuditLogsToEvents(t *testing.T) {
	created := time.Date(2026, 8, 26, 9, 30, 0, 0, time.UTC)
	repo := &stubAuditRepository{logs: []model.AuditLog{
		{ID: 1, CreatedAt: created, RequestID: "req-1", ActorName: "operator", Action: "batch.created", EntityType: "ProductionBatch", EntityID: 7, BeforeState: "null", AfterState: `{"status":"draft"}`},
		{ID: 2, CreatedAt: created.Add(time.Hour), RequestID: "req-2", ActorName: "inspector", Action: "inspection.completed", EntityType: "InspectionSample", EntityID: 3, BeforeState: `{"result":"pending"}`, AfterState: `{"result":"pass"}`},
	}}
	svc := NewAuditService(repo)
	events, err := svc.BatchTimeline(context.Background(), 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.got != 7 {
		t.Fatalf("repo got batch %d, want 7", repo.got)
	}
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	first := events[0]
	if first.Action != "batch.created" || first.ActorName != "operator" || first.RequestID != "req-1" {
		t.Fatalf("unexpected first event: %+v", first)
	}
	if !first.OccurredAt.Equal(created) {
		t.Fatalf("occurredAt = %v, want %v", first.OccurredAt, created)
	}
	if first.BeforeState != "null" || first.AfterState != `{"status":"draft"}` {
		t.Fatalf("state snapshot not preserved: %+v", first)
	}
	second := events[1]
	if second.EntityType != "InspectionSample" || second.EntityID != 3 {
		t.Fatalf("inspection event not mapped: %+v", second)
	}
}

func TestBatchTimelineEmpty(t *testing.T) {
	svc := NewAuditService(&stubAuditRepository{})
	events, err := svc.BatchTimeline(context.Background(), 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("got %d events, want 0", len(events))
	}
}

func TestBatchTimelinePropagatesRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	svc := NewAuditService(&stubAuditRepository{err: repoErr})
	_, err := svc.BatchTimeline(context.Background(), 1)
	if !errors.Is(err, repoErr) {
		t.Fatalf("got %v, want %v", err, repoErr)
	}
}

package service

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"sterile-packaging-release-control/backend/internal/dto"
	"sterile-packaging-release-control/backend/internal/model"
	"sterile-packaging-release-control/backend/internal/repository"
)

type TimelineService interface {
	GetBatchTimeline(context.Context, uint) (*dto.BatchTimeline, error)
}

type timelineService struct {
	batchRepo repository.BatchRepository
	auditRepo repository.AuditRepository
}

func NewTimelineService(batchRepo repository.BatchRepository, auditRepo repository.AuditRepository) TimelineService {
	return &timelineService{batchRepo: batchRepo, auditRepo: auditRepo}
}

var timelineCategories = map[string]string{
	"batch.created":               "batch",
	"batch.updated":               "batch",
	"batch.transitioned":          "batch",
	"inspection.created":          "inspection",
	"inspection.completed":        "inspection",
	"inspection.retest_requested": "inspection",
	"release.decided":             "release",
}

type batchSnapshot struct {
	Status string `json:"status"`
}

type sampleSnapshot struct {
	SampleCode   string `json:"sampleCode"`
	Result       string `json:"result"`
	RetestStatus string `json:"retestStatus"`
}

func (s *timelineService) GetBatchTimeline(ctx context.Context, batchID uint) (*dto.BatchTimeline, error) {
	batch, err := s.batchRepo.Find(ctx, batchID)
	if err != nil {
		return nil, err
	}
	sampleIDs := make([]uint, 0, len(batch.Inspections))
	for _, sample := range batch.Inspections {
		sampleIDs = append(sampleIDs, sample.ID)
	}
	logs, err := s.auditRepo.FindTimeline(ctx, batch.ID, sampleIDs)
	if err != nil {
		return nil, err
	}
	events := make([]dto.TimelineEvent, 0, len(logs))
	for _, log := range logs {
		events = append(events, buildTimelineEvent(log))
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].OccurredAt.Equal(events[j].OccurredAt) {
			return events[i].ID < events[j].ID
		}
		return events[i].OccurredAt.Before(events[j].OccurredAt)
	})
	return &dto.BatchTimeline{BatchID: batch.ID, BatchNo: batch.BatchNo, Events: events}, nil
}

func buildTimelineEvent(log model.AuditLog) dto.TimelineEvent {
	category, ok := timelineCategories[log.Action]
	if !ok {
		category = strings.SplitN(log.Action, ".", 2)[0]
	}
	event := dto.TimelineEvent{
		ID:          log.ID,
		OccurredAt:  log.CreatedAt,
		Action:      log.Action,
		Category:    category,
		EntityType:  log.EntityType,
		EntityID:    log.EntityID,
		ActorID:     log.ActorID,
		ActorName:   log.ActorName,
		RequestID:   log.RequestID,
		BeforeState: normalizeSnapshot(log.BeforeState),
		AfterState:  normalizeSnapshot(log.AfterState),
	}
	switch log.EntityType {
	case "ProductionBatch":
		var before, after batchSnapshot
		_ = json.Unmarshal([]byte(log.BeforeState), &before)
		_ = json.Unmarshal([]byte(log.AfterState), &after)
		event.StatusFrom = before.Status
		event.StatusTo = after.Status
	case "InspectionSample":
		var before, after sampleSnapshot
		_ = json.Unmarshal([]byte(log.BeforeState), &before)
		_ = json.Unmarshal([]byte(log.AfterState), &after)
		event.SampleCode = after.SampleCode
		if event.SampleCode == "" {
			event.SampleCode = before.SampleCode
		}
		event.ResultFrom = before.Result
		event.ResultTo = after.Result
		event.RetestFrom = before.RetestStatus
		event.RetestTo = after.RetestStatus
	}
	return event
}

func normalizeSnapshot(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	return trimmed
}

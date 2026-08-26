package service

import (
	"context"
	"encoding/json"

	"sterile-packaging-release-control/backend/internal/dto"
	"sterile-packaging-release-control/backend/internal/repository"
)

// BatchTimelineService 汇聚批次全过程的审计事件，按时间顺序还原
// 生产、检验、复测到放行的完整链路。
type BatchTimelineService interface {
	Timeline(context.Context, uint) (*dto.BatchTimeline, error)
}

type batchTimelineService struct {
	batchRepo repository.BatchRepository
	auditRepo repository.AuditRepository
}

func NewBatchTimelineService(batchRepo repository.BatchRepository, auditRepo repository.AuditRepository) BatchTimelineService {
	return &batchTimelineService{batchRepo: batchRepo, auditRepo: auditRepo}
}

func (s *batchTimelineService) Timeline(ctx context.Context, batchID uint) (*dto.BatchTimeline, error) {
	batch, err := s.batchRepo.Find(ctx, batchID)
	if err != nil {
		return nil, err
	}
	sampleIDs := make([]uint, 0, len(batch.Inspections))
	for _, sample := range batch.Inspections {
		sampleIDs = append(sampleIDs, sample.ID)
	}
	logs, err := s.auditRepo.FindForBatch(ctx, batch.ID, sampleIDs)
	if err != nil {
		return nil, err
	}
	events := make([]dto.TimelineEvent, 0, len(logs))
	for _, log := range logs {
		from, to := statusTransition(log.EntityType, log.BeforeState, log.AfterState)
		events = append(events, dto.TimelineEvent{
			ID:          log.ID,
			OccurredAt:  log.CreatedAt,
			Category:    categoryForAction(log.Action),
			Action:      log.Action,
			EntityType:  log.EntityType,
			EntityID:    log.EntityID,
			ActorID:     log.ActorID,
			ActorName:   log.ActorName,
			RequestID:   log.RequestID,
			FromStatus:  from,
			ToStatus:    to,
			BeforeState: log.BeforeState,
			AfterState:  log.AfterState,
		})
	}
	return &dto.BatchTimeline{BatchID: batch.ID, BatchNo: batch.BatchNo, Events: events}, nil
}

func categoryForAction(action string) string {
	switch action {
	case "batch.created", "batch.updated", "batch.transitioned":
		return "production"
	case "inspection.created", "inspection.completed", "inspection.retest_requested":
		return "inspection"
	case "release.decided":
		return "release"
	default:
		return "other"
	}
}

// statusTransition 从审计记录的前后状态 JSON 中提取批次或检验的关键状态变化。
func statusTransition(entityType, before, after string) (from, to string) {
	switch entityType {
	case "ProductionBatch":
		return jsonField(before, "status"), jsonField(after, "status")
	case "InspectionSample":
		return inspectionStatus(before), inspectionStatus(after)
	default:
		return "", ""
	}
}

func inspectionStatus(raw string) string {
	result := jsonField(raw, "result")
	retest := jsonField(raw, "retestStatus")
	if result == "" {
		return ""
	}
	if retest != "" && retest != "none" {
		return result + "/" + retest
	}
	return result
}

func jsonField(raw, field string) string {
	if raw == "" || raw == "null" {
		return ""
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return ""
	}
	if value, ok := parsed[field].(string); ok {
		return value
	}
	return ""
}

package dto

import "time"

// TimelineEvent 是批次追溯时间线中的单个事件，来源于不可变更的审计记录，
// 覆盖批次创建/状态变更、检验登记/结果/复测以及放行决定。
type TimelineEvent struct {
	ID          uint      `json:"id"`
	OccurredAt  time.Time `json:"occurredAt"`
	Category    string    `json:"category"`
	Action      string    `json:"action"`
	EntityType  string    `json:"entityType"`
	EntityID    uint      `json:"entityId"`
	ActorID     uint      `json:"actorId"`
	ActorName   string    `json:"actorName"`
	RequestID   string    `json:"requestId"`
	FromStatus  string    `json:"fromStatus,omitempty"`
	ToStatus    string    `json:"toStatus,omitempty"`
	BeforeState string    `json:"beforeState"`
	AfterState  string    `json:"afterState"`
}

// BatchTimeline 返回按时间升序排列的批次全过程事件。
type BatchTimeline struct {
	BatchID uint            `json:"batchId"`
	BatchNo string          `json:"batchNo"`
	Events  []TimelineEvent `json:"events"`
}

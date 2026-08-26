package dto

import "time"

type TimelineEvent struct {
	ID          uint      `json:"id"`
	OccurredAt  time.Time `json:"occurredAt"`
	Action      string    `json:"action"`
	Category    string    `json:"category"`
	EntityType  string    `json:"entityType"`
	EntityID    uint      `json:"entityId"`
	ActorID     uint      `json:"actorId"`
	ActorName   string    `json:"actorName"`
	RequestID   string    `json:"requestId"`
	BeforeState string    `json:"beforeState,omitempty"`
	AfterState  string    `json:"afterState,omitempty"`
	StatusFrom  string    `json:"statusFrom,omitempty"`
	StatusTo    string    `json:"statusTo,omitempty"`
	SampleCode  string    `json:"sampleCode,omitempty"`
	ResultFrom  string    `json:"resultFrom,omitempty"`
	ResultTo    string    `json:"resultTo,omitempty"`
	RetestFrom  string    `json:"retestFrom,omitempty"`
	RetestTo    string    `json:"retestTo,omitempty"`
}

type BatchTimeline struct {
	BatchID uint            `json:"batchId"`
	BatchNo string          `json:"batchNo"`
	Events  []TimelineEvent `json:"events"`
}

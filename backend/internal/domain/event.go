package domain

import "time"

type EventType string

const (
	EventItemLostReported  EventType = "item_lost_reported"
	EventItemFoundReported EventType = "item_found_reported"
	EventMatchDetected     EventType = "match_detected"
	EventClaimCreated      EventType = "claim_created"
	EventItemReturned      EventType = "item_returned"
)

const (
	TopicItems   = "campuslost.items"
	TopicMatches = "campuslost.matches"
	TopicClaims  = "campuslost.claims"
	TopicAudit   = "campuslost.audit"
)

type ItemEvent struct {
	EventID    string    `json:"event_id"`
	EventType  EventType `json:"event_type"`
	ItemID     string    `json:"item_id"`
	UserID     string    `json:"user_id"`
	OccurredAt time.Time `json:"occurred_at"`
}

type MatchEvent struct {
	EventID     string    `json:"event_id"`
	EventType   EventType `json:"event_type"`
	MatchID     string    `json:"match_id"`
	LostItemID  string    `json:"lost_item_id"`
	FoundItemID string    `json:"found_item_id"`
	Score       int       `json:"score"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type ClaimEvent struct {
	EventID    string    `json:"event_id"`
	EventType  EventType `json:"event_type"`
	ClaimID    string    `json:"claim_id"`
	MatchID    string    `json:"match_id"`
	ClaimantID string    `json:"claimant_id"`
	OccurredAt time.Time `json:"occurred_at"`
}

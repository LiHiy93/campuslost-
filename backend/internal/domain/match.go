package domain

import "time"

type MatchStatus string

const (
	MatchStatusPending  MatchStatus = "pending"
	MatchStatusAccepted MatchStatus = "accepted"
	MatchStatusRejected MatchStatus = "rejected"
	MatchStatusExpired  MatchStatus = "expired"
)

type Match struct {
	ID          string      `json:"id"`
	LostItemID  string      `json:"lost_item_id"`
	FoundItemID string      `json:"found_item_id"`
	Score       int         `json:"score"`
	Status      MatchStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
}

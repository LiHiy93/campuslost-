package domain

import "time"

type ClaimStatus string

const (
	ClaimStatusPending  ClaimStatus = "pending"
	ClaimStatusApproved ClaimStatus = "approved"
	ClaimStatusRejected ClaimStatus = "rejected"
)

type Claim struct {
	ID         string      `json:"id"`
	MatchID    string      `json:"match_id"`
	ClaimantID string      `json:"claimant_id"`
	Message    string      `json:"message"`
	Status     ClaimStatus `json:"status"`
	CreatedAt  time.Time   `json:"created_at"`
}

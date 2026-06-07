package domain

import "time"

type ItemType string
type ItemStatus string

const (
	ItemTypeLost  ItemType = "lost"
	ItemTypeFound ItemType = "found"
)

const (
	ItemStatusActive   ItemStatus = "active"
	ItemStatusClaimed  ItemStatus = "claimed"
	ItemStatusReturned ItemStatus = "returned"
	ItemStatusExpired  ItemStatus = "expired"
)

type Item struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Type        ItemType   `json:"type"`
	Category    string     `json:"category"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Location    string     `json:"location"`
	EventTime   time.Time  `json:"event_time"`
	Status      ItemStatus `json:"status"`
	PhotoFileID *string    `json:"photo_file_id,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

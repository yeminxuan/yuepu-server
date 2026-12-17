package entity

import "time"

// Score 曲谱
type Score struct {
	ID        int64     `db:"id" json:"id"`
	Type      string    `db:"score_type" json:"type"`
	Title     string    `db:"title" json:"title"`
	Artist    string    `db:"artist" json:"artist"`
	Content   string    `db:"content" json:"content,omitempty"`
	Username  string    `db:"username" json:"username"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

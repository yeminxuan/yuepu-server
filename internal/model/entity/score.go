package entity

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Score 曲谱
type Score struct {
	Version   string    `db:"version" json:"version,omitempty"`
	ID        int64     `db:"id" json:"id"`
	Type      string    `db:"score_type" json:"type"`
	Title     string    `db:"title" json:"title"`
	Artist    string    `db:"artist" json:"artist"`
	Content   string    `db:"content" json:"content,omitempty"`
	Username  string    `db:"username" json:"username"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

func ScoreVersion(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

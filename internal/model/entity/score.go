package entity

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// ScoreSummary 只包含列表允许返回的字段，正文与编辑版本仅在详情中读取。
type ScoreSummary struct {
	ID        int64     `db:"id" json:"id"`
	Type      string    `db:"score_type" json:"type"`
	Title     string    `db:"title" json:"title"`
	Artist    string    `db:"artist" json:"artist"`
	UserID    int64     `db:"user_id" json:"userId"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// Score 曲谱详情
type Score struct {
	Version   string    `db:"version" json:"version,omitempty"`
	ID        int64     `db:"id" json:"id"`
	Type      string    `db:"score_type" json:"type"`
	Title     string    `db:"title" json:"title"`
	Artist    string    `db:"artist" json:"artist"`
	Content   string    `db:"content" json:"content,omitempty"`
	UserID    int64     `db:"user_id" json:"userId"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

func ScoreVersion(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

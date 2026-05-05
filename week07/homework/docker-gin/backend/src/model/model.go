package model

import (
	"database/sql"
	"time"
)

// User represents a user in the english_learning system.
type User struct {
	ID           uint         `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string       `gorm:"type:varchar(255);not null;uniqueIndex" json:"username"`
	PasswordHash string       `gorm:"type:varchar(255);not null" json:"-"`
	CreatedAt    time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time    `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    sql.NullTime `gorm:"index" json:"deleted_at,omitempty"`
}

// Word represents a vocabulary word saved by a user.
type Word struct {
	ID         uint         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint         `gorm:"not null;index" json:"user_id"`
	Word       string       `gorm:"type:varchar(255);not null" json:"word"`
	Definition string       `gorm:"type:text;not null" json:"definition"`
	Examples   string       `gorm:"type:text" json:"examples,omitempty"`
	AIProvider string       `gorm:"type:varchar(50)" json:"ai_provider,omitempty"`
	CreatedAt  time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time    `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt  sql.NullTime `gorm:"index" json:"deleted_at,omitempty"`

	// Associations
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

// TableName overrides the default table name for User.
func (User) TableName() string {
	return "users"
}

// TableName overrides the default table name for Word.
func (Word) TableName() string {
	return "words"
}

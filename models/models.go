package models

import (
	"time"

	_ "gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Username  string    `gorm:"uniqueIndex;size:50" json:"username"`
	Email     string    `gorm:"uniqueIndex;size:100" json:"email"`
	Password  string    `json:"-"`
	Level     int       `gorm:"default:1" json:"level"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Conversation struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	UserID    uint      `json:"user_id"`
	Title     string    `gorm:"size:200" json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User     User      `gorm:"foreignKey:UserID" json:"-"`
	Messages []Message `json:"messages,omitempty"`
}

type Message struct {
	ID             uint      `gorm:"primarykey" json:"id"`
	ConversationID uint      `json:"conversation_id"`
	Role           string    `gorm:"size:20" json:"role"`
	Content        string    `gorm:"type:text" json:"content"`
	Tokens         int       `json:"tokens"`
	ModelUsed      string    `gorm:"size:50" json:"model_used"`
	CreatedAt      time.Time `json:"created_at"`

	Conversation Conversation `gorm:"foreignKey:ConversationID" json:"-"`
}

type AIModel struct {
	ID            uint   `gorm:"primarykey" json:"id"`
	Name          string `gorm:"size:50" json:"name"`
	Description   string `gorm:"size:200" json:"description"`
	RequiredLevel int    `json:"required_level"`
	MaxTokens     int    `json:"max_tokens"`
	IsActive      bool   `gorm:"default:true" json:"is_active"`
}

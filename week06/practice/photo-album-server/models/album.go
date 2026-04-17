package models

import (
	"time"
)

type Album struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsPublic    int       `json:"is_public"` // 0: 私有, 1: 公有
	CreatedAt   time.Time `json:"created_at"`
	Username    *string   `json:"username,omitempty"`    // 用于公开相册列表
	AvatarURL   *string   `json:"avatar_url,omitempty"`  // 用于公开相册列表
}

type CreateAlbumRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	IsPublic    int    `json:"is_public" binding:"required,oneof=0 1"`
}

type AlbumResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsPublic    int       `json:"is_public"`
	CreatedAt   time.Time `json:"created_at"`
}

type PublicAlbumResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsPublic    int       `json:"is_public"`
	CreatedAt   time.Time `json:"created_at"`
	Username    string    `json:"username"`
	AvatarURL   *string   `json:"avatar_url"`
}

package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"photo-album-server/database"
	"photo-album-server/middleware"
	"photo-album-server/models"

	"github.com/gin-gonic/gin"
)

// CreateAlbum 创建相册
func CreateAlbum(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var req models.CreateAlbumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// 插入相册到数据库
	var albumID int
	var createdAt string
	err := database.DB.QueryRow(
		"INSERT INTO albums (user_id, name, description, is_public) VALUES (?, ?, ?, ?) RETURNING id, created_at",
		userID, req.Name, req.Description, req.IsPublic,
	).Scan(&albumID, &createdAt)

	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create album"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":          albumID,
		"name":        req.Name,
		"description": req.Description,
		"is_public":   req.IsPublic,
		"created_at":  createdAt,
	})
}

// GetMyAlbums 获取当前用户的相册列表
func GetMyAlbums(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	offset := (page - 1) * size

	// 查询相册
	rows, err := database.DB.Query(
		`SELECT id, name, description, is_public, created_at 
		 FROM albums 
		 WHERE user_id = ? 
		 ORDER BY created_at DESC 
		 LIMIT ? OFFSET ?`,
		userID, size, offset,
	)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var albums []models.AlbumResponse
	for rows.Next() {
		var album models.AlbumResponse
		var description sql.NullString
		err := rows.Scan(&album.ID, &album.Name, &description, &album.IsPublic, &album.CreatedAt)
		if err != nil {
			log.Printf("Scan error: %v", err)
			continue
		}
		if description.Valid {
			album.Description = &description.String
		}
		albums = append(albums, album)
	}

	// 获取总数
	var total int
	err = database.DB.QueryRow("SELECT COUNT(*) FROM albums WHERE user_id = ?", userID).Scan(&total)
	if err != nil {
		log.Printf("Count error: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"albums": albums,
		"pagination": gin.H{
			"page":  page,
			"size":  size,
			"total": total,
		},
	})
}

// GetPublicAlbums 获取公开相册列表
func GetPublicAlbums(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	offset := (page - 1) * size

	// 查询公开相册（包含用户信息）
	rows, err := database.DB.Query(
		`SELECT a.id, a.name, a.description, a.is_public, a.created_at, 
		        u.username, u.avatar_url
		 FROM albums a
		 JOIN users u ON a.user_id = u.id
		 WHERE a.is_public = 1
		 ORDER BY a.created_at DESC
		 LIMIT ? OFFSET ?`,
		size, offset,
	)
	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var albums []models.PublicAlbumResponse
	for rows.Next() {
		var album models.PublicAlbumResponse
		var description sql.NullString
		var avatarURL sql.NullString
		err := rows.Scan(&album.ID, &album.Name, &description, &album.IsPublic, 
			&album.CreatedAt, &album.Username, &avatarURL)
		if err != nil {
			log.Printf("Scan error: %v", err)
			continue
		}
		if description.Valid {
			album.Description = &description.String
		}
		if avatarURL.Valid {
			album.AvatarURL = &avatarURL.String
		}
		albums = append(albums, album)
	}

	// 获取总数
	var total int
	err = database.DB.QueryRow("SELECT COUNT(*) FROM albums WHERE is_public = 1").Scan(&total)
	if err != nil {
		log.Printf("Count error: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"albums": albums,
		"pagination": gin.H{
			"page":  page,
			"size":  size,
			"total": total,
		},
	})
}

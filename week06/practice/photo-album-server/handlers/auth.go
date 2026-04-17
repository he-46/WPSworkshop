package handlers

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"photo-album-server/database"
	"photo-album-server/models"
	"photo-album-server/utils"

	"github.com/gin-gonic/gin"
)

const MAX_AVATAR_SIZE = 2 * 1024 * 1024 // 2MB

// 注册处理
func Register(c *gin.Context) {
	// 解析 multipart/form-data
	username := c.PostForm("username")
	password := c.PostForm("password")
	
	if username == "" || password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password are required"})
		return
	}

	// 处理头像文件
	file, header, err := c.Request.FormFile("avatar")
	var avatarURL *string
	
	if err == nil {
		// 验证文件类型
		ext := strings.ToLower(filepath.Ext(header.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "only jpg, png, gif allowed"})
			return
		}

		// 验证文件大小
		if header.Size > MAX_AVATAR_SIZE {
			c.JSON(http.StatusBadRequest, gin.H{"error": "avatar size exceeds 2MB"})
			return
		}

		// 生成唯一文件名
		timestamp := time.Now().Unix()
		hash := md5.Sum([]byte(username + strconv.FormatInt(timestamp, 10)))
		filename := hex.EncodeToString(hash[:]) + ext
		filePath := filepath.Join("uploads", "avatars", filename)

		// 保存文件
		out, err := os.Create(filePath)
		if err != nil {
			log.Printf("Failed to create avatar file: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save avatar"})
			return
		}
		defer out.Close()

		_, err = io.Copy(out, file)
		if err != nil {
			log.Printf("Failed to copy avatar file: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save avatar"})
			return
		}

		avatarURL = &filePath
	} else if err != http.ErrMissingFile {
		// 如果不是缺少文件的错误，则返回错误
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid avatar file"})
		return
	}

	// 密码哈希（简单示例，实际应使用 bcrypt）
	hashedPassword := fmt.Sprintf("%x", md5.Sum([]byte(password)))

	// 插入用户到数据库
	var userID int
	var createdAt time.Time
	err = database.DB.QueryRow(
		"INSERT INTO users (username, password, avatar_url) VALUES (?, ?, ?) RETURNING id, created_at",
		username, hashedPassword, avatarURL,
	).Scan(&userID, &createdAt)

	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
			return
		}
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	// 生成 token
	token, err := utils.GenerateToken(userID, username)
	if err != nil {
		log.Printf("Failed to generate token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	user := models.User{
		ID:        userID,
		Username:  username,
		AvatarURL: avatarURL,
		CreatedAt: createdAt,
	}

	c.JSON(http.StatusCreated, models.LoginResponse{
		Token: token,
		User:  user,
	})
}

// 登录处理
func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// 密码哈希
	hashedPassword := fmt.Sprintf("%x", md5.Sum([]byte(req.Password)))

	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, username, avatar_url, created_at FROM users WHERE username = ? AND password = ?",
		req.Username, hashedPassword,
	).Scan(&user.ID, &user.Username, &user.AvatarURL, &user.CreatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	} else if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// 生成 token
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		log.Printf("Failed to generate token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Token: token,
		User:  user,
	})
}

package db

import (
	"fmt"

	"gin/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// GormDB 全局 GORM 数据库连接
var GormDB *gorm.DB

// InitGorm 初始化 MySQL + GORM 数据库连接
func InitGorm(dsn string) error {
	var err error
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		GormDB = nil
		return fmt.Errorf("连接 MySQL 数据库失败: %v", err)
	}

	if err := db.AutoMigrate(&models.StudentV3{}); err != nil {
		GormDB = nil
		return fmt.Errorf("自动迁移失败: %v", err)
	}

	GormDB = db
	fmt.Println("[INFO] MySQL + GORM 数据库初始化成功")
	return nil
}

// IsGormReady 检查 GORM 数据库连接是否可用
func IsGormReady() bool {
	return GormDB != nil
}

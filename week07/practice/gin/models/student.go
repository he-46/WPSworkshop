package models

// Student 学生信息结构体（v1 内存版本）
type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Grade string `json:"grade"`
}

// StudentV2 学生信息结构体（v2 SQLite 版本）
type StudentV2 struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Grade string `json:"grade"`
}

// StudentV3 学生信息结构体（v3 MySQL + GORM 版本）
type StudentV3 struct {
	ID    int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name  string `json:"name" gorm:"type:varchar(100);not null"`
	Age   int    `json:"age" gorm:"not null"`
	Grade string `json:"grade" gorm:"type:varchar(50);not null"`
}

// StudentV4 学生信息结构体（v4 MySQL + GORM + Redis 缓存版本）
type StudentV4 struct {
	ID    int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name  string `json:"name" gorm:"type:varchar(100);not null"`
	Age   int    `json:"age" gorm:"not null"`
	Grade string `json:"grade" gorm:"type:varchar(50);not null"`
}

// TableName 指定 StudentV3 和 StudentV4 对应的数据库表名
func (StudentV3) TableName() string {
	return "students"
}

func (StudentV4) TableName() string {
	return "students"
}

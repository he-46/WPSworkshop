package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// SQLiteDB 全局 SQLite 数据库连接
var SQLiteDB *sql.DB

// InitSQLite 初始化 SQLite 数据库连接
func InitSQLite(dbPath string) error {
	var err error
	SQLiteDB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("打开 SQLite 数据库失败: %v", err)
	}

	if err = SQLiteDB.Ping(); err != nil {
		return fmt.Errorf("连接 SQLite 数据库失败: %v", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL,
		grade TEXT NOT NULL
	);`

	_, err = SQLiteDB.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("创建学生表失败: %v", err)
	}

	fmt.Println("[INFO] SQLite 数据库初始化成功")
	return nil
}

// CloseSQLite 关闭 SQLite 数据库连接
func CloseSQLite() {
	if SQLiteDB != nil {
		SQLiteDB.Close()
		fmt.Println("[INFO] SQLite 数据库连接已关闭")
	}
}

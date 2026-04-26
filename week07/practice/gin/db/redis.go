package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisClient 全局 Redis 客户端
var RedisClient *redis.Client

// InitRedis 初始化 Redis 连接
func InitRedis(addr string, password string, dbIndex int) error {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       dbIndex,
	})

	ctx := context.Background()
	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		RedisClient = nil
		return fmt.Errorf("连接 Redis 失败: %v", err)
	}

	fmt.Println("[INFO] Redis 缓存初始化成功")
	return nil
}

// IsRedisReady 检查 Redis 连接是否可用
func IsRedisReady() bool {
	return RedisClient != nil
}

// CachePrefix 缓存键前缀
const (
	CachePrefixStudent     = "student:"     // 单个学生缓存前缀
	CachePrefixStudentsAll = "students:all" // 所有学生缓存前缀
)

// SetCache 设置缓存
func SetCache(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("序列化缓存数据失败: %v", err)
	}

	if err := RedisClient.Set(ctx, key, data, expiration).Err(); err != nil {
		return fmt.Errorf("设置缓存失败: %v", err)
	}

	return nil
}

// GetCache 获取缓存
func GetCache(ctx context.Context, key string, dest interface{}) error {
	data, err := RedisClient.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("缓存不存在")
		}
		return fmt.Errorf("获取缓存失败: %v", err)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("反序列化缓存数据失败: %v", err)
	}

	return nil
}

// DeleteCache 删除缓存
func DeleteCache(ctx context.Context, keys ...string) error {
	if err := RedisClient.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("删除缓存失败: %v", err)
	}
	return nil
}

// ClearStudentCache 清除学生相关缓存（增删改操作后调用）
func ClearStudentCache(ctx context.Context) {
	if !IsRedisReady() {
		return
	}

	// 清除所有学生列表缓存
	_ = DeleteCache(ctx, CachePrefixStudentsAll)

	fmt.Println("[INFO] Redis 学生缓存已清除")
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() {
	if RedisClient != nil {
		RedisClient.Close()
		fmt.Println("[INFO] Redis 连接已关闭")
	}
}

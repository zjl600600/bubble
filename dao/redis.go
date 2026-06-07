package dao

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client
var Ctx = context.Background()

func InitRedis() {
	Rdb = redis.NewClient(&redis.Options{
		Addr: "redis:6379",
		Password: "",
		DB:       0,
	})
	fmt.Println("Redis 连接成功")
}

// 缓存数据
func CacheSet(key string, data interface{}, expiration time.Duration) {
	jsonData, _ := json.Marshal(data)
	Rdb.Set(Ctx, key, string(jsonData), expiration)
}

// 获取缓存
func CacheGet(key string) string {
	val, _ := Rdb.Get(Ctx, key).Result()
	return val
}

// 清除缓存
func CacheDel(key string) {
	Rdb.Del(Ctx, key)
}

// 完成时加分
func IncrScore(userID uint, username string) {
	key := "rank:todo_completed"
	Rdb.ZIncrBy(Ctx, key, 1, username)
}

// 撤销完成时减分
func DecrScore(userID uint, username string) {
	key := "rank:todo_completed"
	Rdb.ZIncrBy(Ctx, key, -1, username)
}

// 查排行榜（前10名）
func GetRankList() []redis.Z {
	key := "rank:todo_completed"
	result, _ := Rdb.ZRevRangeWithScores(Ctx, key, 0, 9).Result()
	return result
}

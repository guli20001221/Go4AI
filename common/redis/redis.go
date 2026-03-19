package redis

import (
	"GopherAI/config"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	redisCli "github.com/redis/go-redis/v9"
)

var Rdb *redisCli.Client

var ctx = context.Background()

func Init() {
	conf := config.GetConfig()
	host := conf.RedisConfig.RedisHost
	port := conf.RedisConfig.RedisPort
	password := conf.RedisConfig.RedisPassword
	db := conf.RedisDb
	addr := host + ":" + strconv.Itoa(port)

	Rdb = redisCli.NewClient(&redisCli.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
		Protocol: 2,
	})

}

func SetCaptchaForEmail(email, captcha string) error {
	key := GenerateCaptcha(email)
	expire := 2 * time.Minute
	return Rdb.Set(ctx, key, captcha, expire).Err()
}

func CheckCaptchaForEmail(email, userInput string) (bool, error) {
	key := GenerateCaptcha(email)

	storedCaptcha, err := Rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redisCli.Nil {

			return false, nil
		}

		return false, err
	}

	if strings.EqualFold(storedCaptcha, userInput) {

		// 验证成功后删除 key
		if err := Rdb.Del(ctx, key).Err(); err != nil {

		} else {

		}
		return true, nil
	}

	return false, nil
}

func InitRedisIndex(ctx context.Context, username string, dimension int) error {
	indexName := GenerateKnowledgeBaseIndexName(username)

	info, err := Rdb.Do(ctx, "FT.INFO", indexName).Result()
	if err == nil {
		if currentDim, ok := extractVectorDimension(info); ok {
			if currentDim == dimension {
				return nil
			}
			if err := Rdb.Do(ctx, "FT.DROPINDEX", indexName, "DD").Err(); err != nil {
				return fmt.Errorf("drop redis index failed: %w", err)
			}
		} else {
			return nil
		}
	} else if !strings.Contains(err.Error(), "Unknown index name") {
		return fmt.Errorf("check redis index failed: %w", err)
	}

	prefix := GenerateKnowledgeBasePrefix(username)
	createArgs := []interface{}{
		"FT.CREATE", indexName,
		"ON", "HASH",
		"PREFIX", "1", prefix,
		"SCHEMA",
		"content", "TEXT",
		"file_name", "TAG",
		"doc_id", "TAG",
		"chunk_id", "TAG",
		"chunk_index", "NUMERIC",
		"title", "TEXT",
		"source", "TEXT",
		"start_offset", "NUMERIC",
		"end_offset", "NUMERIC",
		"vector", "VECTOR", "FLAT",
		"6",
		"TYPE", "FLOAT32",
		"DIM", dimension,
		"DISTANCE_METRIC", "COSINE",
	}

	if err := Rdb.Do(ctx, createArgs...).Err(); err != nil {
		return fmt.Errorf("create redis index failed: %w", err)
	}

	return nil
}

func extractVectorDimension(info any) (int, bool) {
	switch value := info.(type) {
	case []interface{}:
		for i := 0; i < len(value)-1; i += 2 {
			key := strings.ToLower(fmt.Sprint(value[i]))
			if key == "dim" {
				dim, err := strconv.Atoi(fmt.Sprint(value[i+1]))
				if err == nil {
					return dim, true
				}
			}
			if dim, ok := extractVectorDimension(value[i+1]); ok {
				return dim, true
			}
		}
		for _, item := range value {
			if dim, ok := extractVectorDimension(item); ok {
				return dim, true
			}
		}
	case map[string]interface{}:
		for key, item := range value {
			if strings.ToLower(key) == "dim" {
				dim, err := strconv.Atoi(fmt.Sprint(item))
				if err == nil {
					return dim, true
				}
			}
			if dim, ok := extractVectorDimension(item); ok {
				return dim, true
			}
		}
	}
	return 0, false
}

package config

import (
	"log"
	"os"
	"strconv"

	"github.com/BurntSushi/toml"
)

type MainConfig struct {
	Port    int    `toml:"port"`
	AppName string `toml:"appName"`
	Host    string `toml:"host"`
}

type EmailConfig struct {
	Authcode string `toml:"authcode"`
	Email    string `toml:"email"`
}

type RedisConfig struct {
	RedisPort     int    `toml:"port"`
	RedisDb       int    `toml:"db"`
	RedisHost     string `toml:"host"`
	RedisPassword string `toml:"password"`
}

type MysqlConfig struct {
	MysqlPort         int    `toml:"port"`
	MysqlHost         string `toml:"host"`
	MysqlUser         string `toml:"user"`
	MysqlPassword     string `toml:"password"`
	MysqlDatabaseName string `toml:"databaseName"`
	MysqlCharset      string `toml:"charset"`
}

type JwtConfig struct {
	ExpireDuration int    `toml:"expire_duration"`
	Issuer         string `toml:"issuer"`
	Subject        string `toml:"subject"`
	Key            string `toml:"key"`
}

type Rabbitmq struct {
	RabbitmqPort     int    `toml:"port"`
	RabbitmqHost     string `toml:"host"`
	RabbitmqUsername string `toml:"username"`
	RabbitmqPassword string `toml:"password"`
	RabbitmqVhost    string `toml:"vhost"`
}

type RagModelConfig struct {
	RagEmbeddingModel   string  `toml:"embeddingModel"`
	RagChatModelName    string  `toml:"chatModelName"`
	RagDocDir           string  `toml:"docDir"`
	RagBaseUrl          string  `toml:"baseUrl"`
	RagDimension        int     `toml:"dimension"`
	ChunkSize           int     `toml:"chunkSize"`
	ChunkOverlap        int     `toml:"chunkOverlap"`
	RetrieveTopK        int     `toml:"retrieveTopK"`
	SimilarityThreshold float64 `toml:"similarityThreshold"`
}

type Config struct {
	EmailConfig    `toml:"emailConfig"`
	RedisConfig    `toml:"redisConfig"`
	MysqlConfig    `toml:"mysqlConfig"`
	JwtConfig      `toml:"jwtConfig"`
	MainConfig     `toml:"mainConfig"`
	Rabbitmq       `toml:"rabbitmqConfig"`
	RagModelConfig `toml:"ragModelConfig"`
}

type RedisKeyConfig struct {
	CaptchaPrefix   string
	IndexName       string
	IndexNamePrefix string
}

var DefaultRedisKeyConfig = RedisKeyConfig{
	CaptchaPrefix:   "captcha:%s",
	IndexName:       "rag_kb:%s:idx",
	IndexNamePrefix: "rag_kb:%s:",
}

var config *Config

func InitConfig() error {
	if _, err := toml.DecodeFile("config/config.toml", config); err != nil {
		log.Fatal(err.Error())
		return err
	}
	applyEnvOverrides(config)
	return nil
}

func GetConfig() *Config {
	if config == nil {
		config = new(Config)
		_ = InitConfig()
	}
	return config
}

func applyEnvOverrides(cfg *Config) {
	cfg.MainConfig.Host = getEnvString("APP_HOST", cfg.MainConfig.Host)
	cfg.MainConfig.Port = getEnvInt("APP_PORT", cfg.MainConfig.Port)

	cfg.Email = getEnvString("SMTP_EMAIL", cfg.Email)
	cfg.Authcode = getEnvString("SMTP_AUTHCODE", cfg.Authcode)

	cfg.RedisHost = getEnvString("REDIS_HOST", cfg.RedisHost)
	cfg.RedisPort = getEnvInt("REDIS_PORT", cfg.RedisPort)
	cfg.RedisPassword = getEnvString("REDIS_PASSWORD", cfg.RedisPassword)
	cfg.RedisDb = getEnvInt("REDIS_DB", cfg.RedisDb)

	cfg.MysqlHost = getEnvString("MYSQL_HOST", cfg.MysqlHost)
	cfg.MysqlPort = getEnvInt("MYSQL_PORT", cfg.MysqlPort)
	cfg.MysqlUser = getEnvString("MYSQL_USER", cfg.MysqlUser)
	cfg.MysqlPassword = getEnvString("MYSQL_PASSWORD", cfg.MysqlPassword)
	cfg.MysqlDatabaseName = getEnvString("MYSQL_DATABASE", cfg.MysqlDatabaseName)
	cfg.MysqlCharset = getEnvString("MYSQL_CHARSET", cfg.MysqlCharset)

	cfg.RabbitmqHost = getEnvString("RABBITMQ_HOST", cfg.RabbitmqHost)
	cfg.RabbitmqPort = getEnvInt("RABBITMQ_PORT", cfg.RabbitmqPort)
	cfg.RabbitmqUsername = getEnvString("RABBITMQ_USERNAME", cfg.RabbitmqUsername)
	cfg.RabbitmqPassword = getEnvString("RABBITMQ_PASSWORD", cfg.RabbitmqPassword)
	cfg.RabbitmqVhost = getEnvString("RABBITMQ_VHOST", cfg.RabbitmqVhost)

	cfg.RagDocDir = getEnvString("RAG_DOC_DIR", cfg.RagDocDir)
	cfg.RagBaseUrl = getEnvString("RAG_BASE_URL", cfg.RagBaseUrl)
	cfg.RagChatModelName = getEnvString("RAG_CHAT_MODEL", cfg.RagChatModelName)
	cfg.RagEmbeddingModel = getEnvString("RAG_EMBEDDING_MODEL", cfg.RagEmbeddingModel)
	cfg.RagDimension = getEnvInt("RAG_DIMENSION", cfg.RagDimension)
	cfg.ChunkSize = getEnvInt("RAG_CHUNK_SIZE", cfg.ChunkSize)
	cfg.ChunkOverlap = getEnvInt("RAG_CHUNK_OVERLAP", cfg.ChunkOverlap)
	cfg.RetrieveTopK = getEnvInt("RAG_RETRIEVE_TOP_K", cfg.RetrieveTopK)
	cfg.SimilarityThreshold = getEnvFloat("RAG_SIMILARITY_THRESHOLD", cfg.SimilarityThreshold)
}

func getEnvString(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvFloat(key string, fallback float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

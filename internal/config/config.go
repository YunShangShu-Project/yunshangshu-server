package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Postgres PostgresConfig
	JWT      JWTConfig
	WeChat   WeChatConfig
	Admin    AdminConfig
	Upload   UploadConfig
}

type ServerConfig struct {
	Port     string
	GinMode  string
	Timezone string
	Location *time.Location
}

type PostgresConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func (p PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Shanghai",
		p.Host, p.Port, p.User, p.Password, p.DBName, p.SSLMode,
	)
}

type JWTConfig struct {
	Secret string
	TTL    time.Duration
}

type WeChatConfig struct {
	AppID              string
	AppSecret          string
	DispatchTemplateID string
	MiniProgramState   string // formal | developer | trial
}

func (w WeChatConfig) IsConfigured() bool {
	return w.AppID != "" && w.AppSecret != ""
}

type AdminConfig struct {
	JWTSecret string
	JWTTTL    time.Duration
}

type UploadConfig struct {
	Dir          string
	PublicPrefix string
	MaxSizeBytes int64
}

func Load() (*Config, error) {
	// 本地开发时自动加载 .env（容器部署场景下不存在时忽略）
	_ = godotenv.Load()

	tz := getEnv("TZ", "Asia/Shanghai")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}

	jwtTTLHours := getEnvInt("JWT_TTL_HOURS", 168) // 默认 7 天
	adminJWTTTLHours := getEnvInt("ADMIN_JWT_TTL_HOURS", 24)
	maxUploadMB := getEnvInt("UPLOAD_MAX_MB", 5)

	cfg := &Config{
		Server: ServerConfig{
			Port:     getEnv("APP_PORT", "8080"),
			GinMode:  getEnv("GIN_MODE", "release"),
			Timezone: tz,
			Location: loc,
		},
		Postgres: PostgresConfig{
			Host:            getEnv("DB_HOST", "postgres"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "yunshanghua"),
			Password:        getEnv("DB_PASSWORD", "yunshanghua123"),
			DBName:          getEnv("DB_NAME", "yunshanghua"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: time.Duration(getEnvInt("DB_CONN_MAX_LIFETIME_MIN", 30)) * time.Minute,
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "change-this-secret-in-production"),
			TTL:    time.Duration(jwtTTLHours) * time.Hour,
		},
		WeChat: WeChatConfig{
			AppID:              strings.TrimSpace(os.Getenv("WECHAT_APP_ID")),
			AppSecret:          strings.TrimSpace(os.Getenv("WECHAT_APP_SECRET")),
			DispatchTemplateID: strings.TrimSpace(os.Getenv("WECHAT_DISPATCH_TEMPLATE_ID")),
			MiniProgramState:   getEnv("WECHAT_MINIPROGRAM_STATE", "formal"),
		},
		Admin: AdminConfig{
			JWTSecret: getEnv("ADMIN_JWT_SECRET", ""),
			JWTTTL:    time.Duration(adminJWTTTLHours) * time.Hour,
		},
		Upload: UploadConfig{
			Dir:          getEnv("UPLOAD_DIR", "./uploads"),
			PublicPrefix: getEnv("UPLOAD_PUBLIC_PREFIX", "/uploads"),
			MaxSizeBytes: int64(maxUploadMB) * 1024 * 1024,
		},
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

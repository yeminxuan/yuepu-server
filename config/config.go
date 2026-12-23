package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
)

// Config 定义应用程序配置结构
type Config struct {
	SeaweedFS struct {
		FilerURL string `yaml:"filer_url"`
	} `yaml:"seaweedfs"`
	Redis struct {
		Addr     string
		Username string
		Password string
		DB       int
	} `yaml:"redis"`
	RunMode  string         `yaml:"-"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	JWT      JWTConfig      `yaml:"jwt"`
	// RegisterToken 注册接口固定口令，调用方需通过 X-Register-Token 请求头携带
	// 为空时注册功能关闭，生产环境建议用 REGISTER_TOKEN 环境变量注入而不是写进配置文件
	RegisterToken string `yaml:"register_token"`

	CORS           CORSConfig `yaml:"cors"`
	TrustedProxies []string   `yaml:"trusted_proxies"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver string `yaml:"driver"`
	DSN    string `yaml:"dsn"`
}

// JWTConfig 令牌配置
type JWTConfig struct {
	Secret string `yaml:"secret"`
	// 过期时间（小时）
	ExpireHours int `yaml:"expire_hours"`
}

// CORSConfig CORS配置
type CORSConfig struct {
	AllowAllOrigins bool     `yaml:"allow_all_origins"`
	AllowOrigins    []string `yaml:"allow_origins"`
	AllowMethods    []string `yaml:"allow_methods"`
	AllowHeaders    []string `yaml:"allow_headers"`
}

var AppConfig Config

// findProjectRoot 从当前目录向上查找包含 go.mod 的目录作为项目根目录
func findProjectRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	// 找不到则回退到当前目录
	wd, _ := os.Getwd()
	return wd
}

// LoadConfig 加载配置文件
func LoadConfig() error {
	runMode := os.Getenv("RUN_MODE")
	if runMode == "" {
		runMode = "development"
	}
	if runMode != "development" && runMode != "production" {
		return fmt.Errorf("invalid RUN_MODE %q: expected development or production", runMode)
	}
	configFile := filepath.Join(findProjectRoot(), "conf", "config."+runMode+".yaml")

	// 读取配置文件
	content, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// 解析YAML配置
	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg.RunMode = runMode
	AppConfig = cfg

	// 环境变量覆盖（便于本地 / 容器部署时覆盖敏感配置）
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		AppConfig.JWT.Secret = secret
	}
	if url := os.Getenv("SEAWEEDFS_FILER_URL"); url != "" {
		AppConfig.SeaweedFS.FilerURL = url
	}
	if host := os.Getenv("SERVER_HOST"); host != "" {
		AppConfig.Server.Host = host
	}
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		AppConfig.Redis.Addr = addr
	}
	if user := os.Getenv("REDIS_USERNAME"); user != "" {
		AppConfig.Redis.Username = user
	}
	if password := os.Getenv("REDIS_PASSWORD"); password != "" {
		AppConfig.Redis.Password = password
	}
	if dsn := os.Getenv("DB_DSN"); dsn != "" {
		AppConfig.Database.DSN = dsn
	}
	if port := os.Getenv("SERVER_PORT"); port != "" {
		AppConfig.Server.Port = port
	}
	if key := os.Getenv("REGISTER_TOKEN"); key != "" {
		AppConfig.RegisterToken = key
	}

	log.Printf("Loaded config from %s, run mode: %s", configFile, AppConfig.RunMode)
	return nil
}

// GetConfig 获取配置实例
func GetConfig() Config {
	return AppConfig
}

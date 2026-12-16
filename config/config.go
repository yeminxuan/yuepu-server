package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
)

// Config 定义应用程序配置结构
type Config struct {
	RunMode        string         `yaml:"run_mode"`
	Server         ServerConfig   `yaml:"server"`
	Database       DatabaseConfig `yaml:"database"`
	JWT            JWTConfig      `yaml:"jwt"`
	Auth           AuthConfig     `yaml:"auth"`
	CORS           CORSConfig     `yaml:"cors"`
	TrustedProxies []string       `yaml:"trusted_proxies"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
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

// AuthConfig 演示账号（后续可替换为数据库用户表）
type AuthConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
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
	runMode := strings.ToLower(os.Getenv("RUN_MODE"))
	if runMode == "" {
		runMode = "dev"
	}

	projectRoot := findProjectRoot()

	// 根据运行模式选择配置文件
	var configFileName string
	switch runMode {
	case "dev", "development":
		configFileName = "conf/config.development.yaml"
	case "prod", "production":
		configFileName = "conf/config.production.yaml"
	default:
		configFileName = fmt.Sprintf("conf/config.%s.yaml", runMode)
	}

	configFile := filepath.Join(projectRoot, configFileName)

	// 检查文件是否存在，如果不存在则尝试使用默认配置文件
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		configFile = filepath.Join(projectRoot, "conf/config.yaml")
		log.Printf("Config file not found, using default %s", configFile)
	}

	// 读取配置文件
	content, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// 解析YAML配置
	if err := yaml.Unmarshal(content, &AppConfig); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	AppConfig.RunMode = runMode

	// 环境变量覆盖（便于本地 / 容器部署时覆盖敏感配置）
	if dsn := os.Getenv("DB_DSN"); dsn != "" {
		AppConfig.Database.DSN = dsn
	}
	if port := os.Getenv("SERVER_PORT"); port != "" {
		AppConfig.Server.Port = port
	}

	log.Printf("Loaded config from %s, run mode: %s", configFile, AppConfig.RunMode)
	return nil
}

// GetConfig 获取配置实例
func GetConfig() Config {
	return AppConfig
}

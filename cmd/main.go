package main

import (
	"crypto/rand"
	"log"
	"os"
	"strings"

	"music-8-pu-server/config"
	"music-8-pu-server/internal/router"
	"music-8-pu-server/pkg/db"
	"music-8-pu-server/utils/token"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 加载配置文件
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	appConfig := config.GetConfig()
	log.Printf("RUN_Mode: %s", appConfig.RunMode)

	// 2. 初始化 sqlx
	if err := db.InitMysql(appConfig.Database.DSN); err != nil {
		log.Fatal("mysql connect fail:", err)
	}

	// 3. 初始化 JWT 密钥与有效期
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		if appConfig.RunMode == "prod" || appConfig.RunMode == "production" {
			log.Fatal("JWT_SECRET required")
		}
		secret = rand.Text()
	}
	token.Init(secret, appConfig.JWT.ExpireHours)

	// 4. 启动 gin
	r := gin.Default()

	// 5. 配置 CORS 中间件（完全由配置文件驱动）
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowMethods = appConfig.CORS.AllowMethods
	corsConfig.AllowHeaders = appConfig.CORS.AllowHeaders
	if appConfig.CORS.AllowAllOrigins {
		corsConfig.AllowAllOrigins = true
	} else {
		// 按白名单匹配，支持通配符 http://localhost:*
		corsConfig.AllowOriginFunc = func(origin string) bool {
			for _, allowedOrigin := range appConfig.CORS.AllowOrigins {
				if allowedOrigin == origin {
					return true
				}
				if strings.HasSuffix(allowedOrigin, ":*") {
					prefix := strings.TrimSuffix(allowedOrigin, ":*")
					if origin == prefix || strings.HasPrefix(origin, prefix+":") {
						return true
					}
				}
			}
			return false
		}
	}
	r.Use(cors.New(corsConfig))

	// 6. 设置信任代理
	r.SetTrustedProxies(appConfig.TrustedProxies)

	// 7. 注册路由
	router.RegisterHealthRoute(r)
	router.RegisterAuthRoute(r)
	router.RegisterScoreRoute(r)
	router.RegisterMarkShortcutRoute(r)

	// 8. 启动服务
	if err := r.Run(os.Getenv("SERVER_HOST") + ":" + appConfig.Server.Port); err != nil {
		log.Fatalf("server start fail: %v", err)
	}
}

// @title           Nuribom API
// @version         1.0
// @description     누리봄 백엔드 API 서버
// @host            localhost:8080
// @BasePath        /api/v1

package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rlarjs/nuribom-backend/api"
	_ "github.com/rlarjs/nuribom-backend/docs"
	"github.com/rlarjs/nuribom-backend/internal/db"
)

func main() {
	// 1. 환경변수 로드
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2. DB 연결
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("Unable to ping database: %v", err)
	}
	log.Println("Database connected")

	// 3. sqlc 쿼리 초기화
	queries := db.New(pool)

	// 4. Fiber 앱 초기화
	app := fiber.New(fiber.Config{
		AppName: "Nuribom API v1",
	})

	// 5. 미들웨어 등록
	app.Use(recover.New())  // 패닉 복구
	app.Use(logger.New())   // 요청 로깅
	app.Use(cors.New(cors.Config{
		AllowOrigins: os.Getenv("ALLOWED_ORIGINS"),
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// 6. 라우트 등록
	api.RegisterRoutes(app, queries)

	// 7. 서버 시작
	port := os.Getenv("APP_PORT")
	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

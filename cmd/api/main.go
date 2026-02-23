package main

import (
	"database/sql"
	"log"
	"os"
	"time"

	"ebay-product-catalog-api/internal/cache"
	"ebay-product-catalog-api/internal/config"
	"ebay-product-catalog-api/internal/handlers"
	"ebay-product-catalog-api/internal/middleware"
	"ebay-product-catalog-api/internal/repository/postgres"
	"ebay-product-catalog-api/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = os.Setenv("TZ", "UTC")

	_ = godotenv.Load()
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return err
	}

	runMigrations(db)

	var cacheSvc services.CacheService
	redisCache, err := cache.NewRedisCache(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Printf("Redis unavailable, using noop cache: %v", err)
		cacheSvc = &cache.NoopCache{}
	} else {
		cacheSvc = &cache.CacheAdapter{RedisCache: redisCache}
	}

	productRepo := postgres.NewProductRepository(db)
	userRepo := postgres.NewUserRepository(db)
	categoryRepo := postgres.NewCategoryRepository(db)

	authService := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpireHours)
	productService := services.NewProductService(productRepo, cacheSvc)
	searchService := services.NewSearchService(productRepo, cacheSvc)

	productHandler := handlers.NewProductHandler(productService)
	searchHandler := handlers.NewSearchHandler(searchService)
	authHandler := handlers.NewAuthHandler(authService)
	categoryHandler := handlers.NewCategoryHandler(categoryRepo)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logging())
	r.Use(middleware.RateLimit(100, time.Minute)) // 100 req/min

	api := r.Group("/api/v1")
	{
		// Auth (public)
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)

		// Protected auth
		api.GET("/users/me", middleware.Auth(authService), authHandler.GetMe)

		// Products (public read)
		api.GET("/products", productHandler.List)
		api.GET("/products/:id", productHandler.GetByID)

		// Products (protected write)
		api.POST("/products", middleware.Auth(authService), productHandler.Create)
		api.PUT("/products/:id", middleware.Auth(authService), productHandler.Update)
		api.DELETE("/products/:id", middleware.Auth(authService), productHandler.Delete)

		// Search
		api.GET("/search", searchHandler.Search)

		// Categories
		api.GET("/categories", categoryHandler.List)
		api.GET("/categories/:id/products", categoryHandler.GetProductsByCategory)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	addr := ":" + cfg.ServerPort
	log.Printf("Server starting on %s", addr)
	return r.Run(addr)
}

func runMigrations(db *sql.DB) {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			slug VARCHAR(255) UNIQUE NOT NULL,
			description TEXT,
			parent_id UUID REFERENCES categories(id),
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS products (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID REFERENCES users(id) ON DELETE CASCADE,
			category_id UUID REFERENCES categories(id),
			title VARCHAR(500) NOT NULL,
			description TEXT,
			price DECIMAL(10,2) NOT NULL,
			currency VARCHAR(3) DEFAULT 'USD',
			condition VARCHAR(50),
			quantity INTEGER DEFAULT 1,
			image_url VARCHAR(500),
			status VARCHAR(50) DEFAULT 'active',
			views INTEGER DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS product_images (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			product_id UUID REFERENCES products(id) ON DELETE CASCADE,
			image_url VARCHAR(500) NOT NULL,
			is_primary BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
	}
	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			log.Printf("Migration warning: %v", err)
		}
	}
}


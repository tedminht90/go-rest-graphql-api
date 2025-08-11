package main

// Package main - Điểm khởi đầu của ứng dụng Go User GraphQL REST API
// Tệp này khởi tạo và cấu hình server với cả REST API và GraphQL endpoint

import (
	"go_user_graphql_rest/graph"                               // GraphQL schema và resolver
	"go_user_graphql_rest/internal/infrastructure/config"      // Cấu hình ứng dụng
	"go_user_graphql_rest/internal/infrastructure/persistence" // Database và repository
	"go_user_graphql_rest/internal/interfaces/api/routes"      // REST API routes
	"go_user_graphql_rest/internal/usecase"                    // Business logic layer
	"log"                                                      // Logging cơ bản

	// For os.Getenv
	"github.com/99designs/gqlgen/graphql/handler"    // GraphQL server handler
	"github.com/99designs/gqlgen/graphql/playground" // GraphQL playground UI
	"github.com/gin-contrib/cors"                    // CORS middleware cho Gin
	"github.com/gin-gonic/gin"                       // Web framework
	"github.com/joho/godotenv"                       // Import godotenv
	"go.uber.org/zap"                                // Structured logging
)

func main() {
	// Load .env file
	godotenv.Load()
	// Tải cấu hình từ file config.yml
	// LoadConfig() đọc các thiết lập như database connection, server port
	config, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Lỗi khi tải cấu hình: %v", err)
	}

	// Khởi tạo Zap logger cho production
	// Zap là thư viện logging hiệu suất cao với structured logging
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Không thể khởi tạo zap logger: %v", err)
	}
	defer logger.Sync() // Đảm bảo flush tất cả log khi thoát

	// Khởi tạo kết nối PostgreSQL database
	// NewPostgresDB() tạo GORM DB instance với cấu hình từ config
	db, err := persistence.NewPostgresDB(config)
	if err != nil {
		logger.Fatal("Lỗi khi khởi tạo database", zap.Error(err))
	}

	// Khởi tạo các layer theo Clean Architecture:
	// 1. Repository: Tương tác với database (Data Access Layer)
	// 2. Service: Chứa business logic (Use Case Layer)
	userRepository := persistence.NewUserRepository(db)
	userService := usecase.NewUserService(userRepository)

	// Khởi tạo Gin router với middleware mặc định (logger, recovery)
	router := gin.Default()

	// Thêm CORS middleware để cho phép cross-origin requests
	// Cần thiết cho frontend gọi API từ domain khác
	router.Use(cors.Default())

	// Cấu hình các REST API endpoints (/api/users/*)
	// SetupRoutes() đăng ký tất cả HTTP routes cho CRUD operations
	routes.SetupRoutes(router, db)

	// Cấu hình GraphQL server
	// NewExecutableSchema() tạo GraphQL schema từ file .graphqls
	// Resolver chứa implementation cho các GraphQL queries/mutations
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{UserService: userService},
	}))

	// Endpoint chính cho GraphQL queries và mutations
	// POST /graphql - nhận GraphQL query trong request body
	router.POST("/graphql", func(c *gin.Context) {
		srv.ServeHTTP(c.Writer, c.Request)
	})

	// GraphQL Playground - UI để test và khám phá GraphQL API
	// GET /playground - mở giao diện web để viết và thực thi GraphQL queries
	router.GET("/playground", func(c *gin.Context) {
		playground.Handler("GraphQL playground", "/graphql").ServeHTTP(c.Writer, c.Request)
	})

	// Khởi động HTTP server trên port được cấu hình
	// router.Run() bắt đầu lắng nghe requests trên địa chỉ :port
	log.Fatal(router.Run(":" + config.Server.Port))
}

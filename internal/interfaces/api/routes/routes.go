package routes

import (
	"go_user_graphql_rest/internal/infrastructure/persistence"
	"go_user_graphql_rest/internal/interfaces/api/handlers"
	"go_user_graphql_rest/internal/usecase"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes configures the application's routes.
func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// Create a new UserRepository.
	userRepository := persistence.NewUserRepository(db)

	// Create a new UserService.
	userService := usecase.NewUserService(userRepository)

	// Create a new UserHandler.
	userHandler := handlers.NewUserHandler(userService)

	// Create a new HealthHandler.
	healthHandler := handlers.NewHealthHandler(db)

	// Health check route
	router.GET("/healthz", healthHandler.HealthCheck)

	// Group routes under the /api/v1 prefix
	api := router.Group("/api/v1")

	// User routes
	user := api.Group("/users")
	user.GET("/:id", userHandler.GetUser)
	user.POST("/", userHandler.CreateUser)
	user.PUT("/:id", userHandler.UpdateUser)
	user.DELETE("/:id", userHandler.DeleteUser)
	user.GET("/", userHandler.GetUsers)

}

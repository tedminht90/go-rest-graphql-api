package handlers

import (
	"database/sql"                           // SQL error types
	"go_user_graphql_rest/internal/domain"   // Domain entities
	"go_user_graphql_rest/internal/usecase"  // Business logic layer
	"net/http"                               // HTTP status codes
	"strconv"                                // String conversion utilities

	"github.com/gin-gonic/gin"               // Web framework
)

// UserHandler xử lý các HTTP requests liên quan đến User (Presentation Layer)
// Tuân theo Clean Architecture: Handler -> Service -> Repository -> Database
// Chứa các methods để handle REST API endpoints

// UserHandler struct chứa dependency injection cho UserService
type UserHandler struct {
	// userService - Interface để tương tác với business logic layer
	// Sử dụng interface để tách biệt presentation khỏi use case implementation
	userService usecase.UserService
}

// CreateUserRequest - DTO (Data Transfer Object) cho việc tạo user mới
// Chứa các field bắt buộc để tạo user qua REST API
type CreateUserRequest struct {
	// Name - Tên người dùng (bắt buộc)
	Name string `json:"name"`
	
	// Email - Email người dùng (bắt buộc)
	Email string `json:"email"`
}

// UpdateUserRequest - DTO cho việc cập nhật user
// Sử dụng omitempty để cho phép partial update (chỉ update các field được gửi)
type UpdateUserRequest struct {
	// Name - Tên mới (tùy chọn)
	Name string `json:"name,omitempty"`
	
	// Email - Email mới (tùy chọn)
	Email string `json:"email,omitempty"`
}

// NewUserHandler - Factory function tạo UserHandler instance
// Dependency Injection: nhận UserService interface qua parameter
// Trả về concrete struct pointer để có thể bind với Gin routes
func NewUserHandler(userService usecase.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetUser - Xử lý GET /api/users/:id request
// Lấy thông tin user theo ID từ URL parameter
func (h *UserHandler) GetUser(c *gin.Context) {
	// Lấy ID từ URL parameter (:id trong route definition)
	idStr := c.Param("id")
	
	// Convert string ID thành int64 để tương thích với database
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		// Trả về 400 Bad Request nếu ID không hợp lệ
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Gọi UserService để lấy thông tin user
	user, err := h.userService.GetUser(id)
	if err != nil {
		// Trả về 404 Not Found nếu không tìm thấy user
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Trả về 200 OK với user data dưới dạng JSON
	c.JSON(http.StatusOK, user)
}

// CreateUser - Xử lý POST /api/users request
// Tạo user mới từ JSON request body
func (h *UserHandler) CreateUser(c *gin.Context) {
	// Khởi tạo DTO để nhận dữ liệu từ client
	req := new(CreateUserRequest)
	
	// Bind JSON request body vào DTO struct
	// ShouldBindJSON() tự động parse JSON và validate theo struct tags
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Validation cơ bản ở presentation layer
	// Business validation sẽ được thực hiện ở service layer
	if req.Name == "" || req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name and Email are required"})
		return
	}

	// Convert DTO thành Domain entity
	user := &domain.User{
		Name:  req.Name,
		Email: req.Email,
		// CreatedAt và UpdatedAt sẽ được GORM tự động set
	}

	// Gọi UserService để xử lý business logic và lưu database
	createdUser, err := h.userService.CreateUser(user)
	if err != nil {
		// Trả về 500 Internal Server Error nếu có lỗi
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Trả về 201 Created với user data đã được tạo (bao gồm ID, timestamps)
	c.JSON(http.StatusCreated, createdUser)
}

// UpdateUser - Xử lý PUT /api/users/:id request
// Cập nhật thông tin user hiện có (partial update)
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// Lấy ID từ URL parameter
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Bind JSON request body vào UpdateUserRequest DTO
	req := new(UpdateUserRequest)
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Lấy user hiện tại từ database để merge updates
	// Đảm bảo user tồn tại trước khi update
	user, err := h.userService.GetUser(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Apply partial updates - chỉ update các field được gửi trong request
	// omitempty trong DTO giúp bỏ qua các field rỗng
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	// Gọi UserService để update vào database
	updatedUser, err := h.userService.UpdateUser(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	// Trả về 200 OK với updated user data
	c.JSON(http.StatusOK, updatedUser)
}

// DeleteUser - Xử lý DELETE /api/users/:id request
// Xóa user khỏi hệ thống (hard delete)
func (h *UserHandler) DeleteUser(c *gin.Context) {
	// Lấy ID từ URL parameter
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Gọi UserService để xóa user
	err = h.userService.DeleteUser(id)
	if err != nil {
		// Kiểm tra xem lỗi có phải là "record not found" không
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		// Các lỗi khác (database connection, constraints, etc.)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	// Trả về 204 No Content - delete thành công, không có response body
	c.Status(http.StatusNoContent)
}

// GetUsers - Xử lý GET /api/users request
// Lấy danh sách users với cursor-based pagination
func (h *UserHandler) GetUsers(c *gin.Context) {
	// Lấy query parameters với giá trị mặc định
	// DefaultQuery() trả về default value nếu parameter không tồn tại
	cursorStr := c.DefaultQuery("cursor", "0")   // Bắt đầu từ đầu nếu không có cursor
	limitStr := c.DefaultQuery("limit", "20")    // Mặc định 20 records per page

	// Convert cursor string thành int64
	cursor, err := strconv.ParseInt(cursorStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cursor"})
		return
	}

	// Convert limit string thành int và validate > 0
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit"})
		return
	}

	// Gọi UserService để lấy paginated users
	// Trả về: users data, nextCursor cho page tiếp theo, hasMore flag
	users, nextCursor, hasMore, err := h.userService.GetUsers(cursor, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}

	// Trả về JSON response với pagination metadata
	// Format tương thích với GraphQL SearchUsersResult
	c.JSON(http.StatusOK, gin.H{
		"data":       users,        // Danh sách users trong page hiện tại
		"nextCursor": nextCursor,   // Cursor cho page tiếp theo
		"hasMore":    hasMore,      // Còn data không cho page tiếp theo
	})
}

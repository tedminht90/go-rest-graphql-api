package usecase

import (
	"go_user_graphql_rest/internal/domain"
	"go_user_graphql_rest/internal/infrastructure/persistence"
)

// UserService định nghĩa interface cho user service (Use Case Layer)
// Đây là nơi chứa tất cả business logic liên quan đến user
// Interface này giúp tách biệt business logic khỏi implementation details

// UserService interface - Contract cho tất cả operations với User
type UserService interface {
	// GetUser - Lấy thông tin user theo ID
	GetUser(id int64) (*domain.User, error)
	
	// CreateUser - Tạo user mới với validation business rules
	CreateUser(user *domain.User) (*domain.User, error)
	
	// UpdateUser - Cập nhật thông tin user hiện có
	UpdateUser(user *domain.User) (*domain.User, error)
	
	// DeleteUser - Xóa user theo ID
	DeleteUser(id int64) error
	
	// GetUsers - Lấy danh sách users với cursor-based pagination
	GetUsers(cursor int64, limit int) ([]domain.User, int64, bool, error)
}

// userService implement UserService interface
// Chứa concrete implementation của business logic
// Dependency Injection: nhận UserRepository qua constructor

type userService struct {
	// userRepository - Interface để tương tác với database layer
	// Sử dụng interface để tách biệt use case khỏi infrastructure details
	userRepository persistence.UserRepository
}

// NewUserService - Factory function tạo instance UserService
// Nhận UserRepository dependency qua parameter (Dependency Injection)
// Trả về interface UserService để hide implementation details
func NewUserService(userRepository persistence.UserRepository) UserService {
	return &userService{
		userRepository: userRepository,
	}
}

// GetUser - Business logic để lấy thông tin user theo ID
// Có thể thêm validation, logging, hoặc business rules tại đây
func (s *userService) GetUser(id int64) (*domain.User, error) {
	// Delegate call đến repository layer để lấy dữ liệu từ database
	return s.userRepository.FindByID(id)
}

// CreateUser - Business logic để tạo user mới
// Có thể thêm validation email, check duplicate, business rules
func (s *userService) CreateUser(user *domain.User) (*domain.User, error) {
	// TODO: Thêm business validation ở đây (email format, duplicate check, etc.)
	// Delegate call đến repository layer để lưu vào database
	return s.userRepository.Create(user)
}

// UpdateUser - Business logic để cập nhật user
// Có thể thêm validation, check permission, audit log
func (s *userService) UpdateUser(user *domain.User) (*domain.User, error) {
	// TODO: Thêm business validation và authorization logic
	// Delegate call đến repository layer để update database
	return s.userRepository.Update(user)
}

// DeleteUser - Business logic để xóa user
// Có thể thêm check cascading delete, soft delete, permission
func (s *userService) DeleteUser(id int64) error {
	// TODO: Thêm business rules (soft delete, check references, etc.)
	// Delegate call đến repository layer để xóa khỏi database
	return s.userRepository.Delete(id)
}

// GetUsers - Business logic để lấy danh sách users với pagination
// Implement cursor-based pagination cho performance tốt với large dataset
func (s *userService) GetUsers(cursor int64, limit int) ([]domain.User, int64, bool, error) {
	// TODO: Thêm business logic (filter by permission, default limits, etc.)
	// Delegate call đến repository layer để query database
	return s.userRepository.GetAll(cursor, limit)
}

package persistence

import (
	"go_user_graphql_rest/internal/domain"

	"gorm.io/gorm"
)

// UserRepository định nghĩa interface cho data access layer
// Chứa tất cả database operations liên quan đến User entity
// Repository pattern giúp tách biệt business logic khỏi database implementation

// UserRepository interface - Contract cho tất cả database operations
type UserRepository interface {
	// FindByID - Tìm user theo primary key ID
	FindByID(id int64) (*domain.User, error)
	
	// Create - Thêm user mới vào database
	Create(user *domain.User) (*domain.User, error)
	
	// Update - Cập nhật thông tin user trong database
	Update(user *domain.User) (*domain.User, error)
	
	// Delete - Xóa user khỏi database theo ID
	Delete(id int64) error
	
	// GetAll - Lấy danh sách users với cursor-based pagination
	GetAll(cursor int64, limit int) ([]domain.User, int64, bool, error)
}

// userRepository implement UserRepository interface với GORM
// Chứa concrete implementation cho PostgreSQL database operations
// Sử dụng GORM ORM để simplify database interactions

type userRepository struct {
	// db - GORM database connection instance
	// *gorm.DB cung cấp methods để thực hiện CRUD operations
	db *gorm.DB
}

// NewUserRepository - Factory function tạo UserRepository instance
// Nhận GORM DB connection qua dependency injection
// Trả về interface để hide implementation details
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

// FindByID - Tìm user theo ID sử dụng GORM
// GORM First() method tự động generate SQL: SELECT * FROM users WHERE id = ? LIMIT 1
func (r *userRepository) FindByID(id int64) (*domain.User, error) {
	var user domain.User
	// First() tìm record đầu tiên match với condition
	// Trả về gorm.ErrRecordNotFound nếu không tìm thấy
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Create - Thêm user mới vào database
// GORM Create() tự động generate INSERT SQL và populate ID, timestamps
func (r *userRepository) Create(user *domain.User) (*domain.User, error) {
	// Create() thực hiện INSERT và tự động set ID, CreatedAt, UpdatedAt
	// GORM hooks sẽ tự động gọi BeforeCreate callbacks nếu có
	if err := r.db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// Update - Cập nhật user trong database
// GORM Save() update tất cả fields và tự động set UpdatedAt timestamp
func (r *userRepository) Update(user *domain.User) (*domain.User, error) {
	// Save() thực hiện UPDATE với tất cả fields của struct
	// Tự động update UpdatedAt timestamp, gọi BeforeUpdate hooks
	if err := r.db.Save(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// Delete - Xóa user khỏi database theo ID
// GORM Delete() thực hiện hard delete (DELETE FROM users WHERE id = ?)
func (r *userRepository) Delete(id int64) error {
	// Delete() với empty struct và ID sẽ delete record có primary key = id
	// Có thể implement soft delete bằng cách thêm gorm.DeletedAt field
	if err := r.db.Delete(&domain.User{}, id).Error; err != nil {
		return err
	}
	return nil
}

// GetAll - Lấy danh sách users với cursor-based pagination
// Cursor-based pagination hiệu quả hơn offset-based cho large datasets
func (r *userRepository) GetAll(cursor int64, limit int) ([]domain.User, int64, bool, error) {
	var users []domain.User
	var hasMore bool

	// Fetch limit + 1 để check xem có more records không
	// Where("id > ?", cursor) - chỉ lấy records sau cursor
	// Order("id asc") - sắp xếp theo ID tăng dần để consistent pagination
	query := r.db.Where("id > ?", cursor).Order("id asc").Limit(limit + 1).Find(&users)
	if err := query.Error; err != nil {
		return nil, 0, false, err
	}

	// Nếu fetch được nhiều hơn limit, có nghĩa là còn more records
	if len(users) > limit {
		hasMore = true
		users = users[:limit] // Trim slice về đúng limit requested
	} else {
		hasMore = false
	}

	// nextCursor sẽ là ID của record cuối trong page hiện tại
	// Client sử dụng nextCursor này cho request page tiếp theo
	var nextCursor int64
	if len(users) > 0 {
		nextCursor = users[len(users)-1].ID
	} else {
		nextCursor = cursor
	}

	return users, nextCursor, hasMore, nil
}

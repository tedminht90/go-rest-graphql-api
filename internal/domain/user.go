package domain

import "time"

// User đại diện cho một người dùng trong hệ thống
// Dựa trên model Node.js, bao gồm ID, Name, Email và timestamps
// Domain layer chứa các business entities và rules, không phụ thuộc vào external layers

// User struct định nghĩa cấu trúc dữ liệu của user entity
// Sử dụng GORM tags để mapping với PostgreSQL database
type User struct {
	// ID - Khóa chính tự động tăng, kiểu int64 để tương thích với PostgreSQL bigserial
	ID int64 `json:"id" gorm:"primaryKey;autoIncrement"`
	
	// Name - Tên người dùng, bắt buộc có giá trị
	Name string `json:"name"`
	
	// Email - Địa chỉ email duy nhất của người dùng
	Email string `json:"email"`
	
	// CreatedAt - Thời điểm tạo user, tự động set bởi GORM
	CreatedAt time.Time `json:"createdAt"`
	
	// UpdatedAt - Thời điểm cập nhật cuối, tự động update bởi GORM
	UpdatedAt time.Time `json:"updatedAt"`
}

//go:generate go run github.com/99designs/gqlgen generate

package graph

// GraphQL Resolver - Implementation cho tất cả GraphQL queries và mutations
// File này chứa các resolver functions map với GraphQL schema
// GQLGEN tự động generate resolver interface, chúng ta implement concrete methods

// Cảnh báo: Code này sẽ được cập nhật khi schema thay đổi
// Implementation cũ sẽ được giữ lại trong comment section

import (
	"context"
	"go_user_graphql_rest/internal/domain"
	"go_user_graphql_rest/internal/usecase"
	"strconv"
)

type Resolver struct {
	UserService usecase.UserService
}

// CreateUser is the resolver for the createUser field.
func (r *mutationResolver) CreateUser(ctx context.Context, name string, email string) (*domain.User, error) {
	user := &domain.User{
		Name:  name,
		Email: email,
	}
	return r.UserService.CreateUser(user)
}

// UpdateUser is the resolver for the updateUser field.
func (r *mutationResolver) UpdateUser(ctx context.Context, id string, name *string, email *string) (*domain.User, error) {
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}

	user, err := r.UserService.GetUser(parsedID)
	if err != nil {
		return nil, err
	}

	if name != nil {
		user.Name = *name
	}
	if email != nil {
		user.Email = *email
	}

	return r.UserService.UpdateUser(user)
}

// DeleteUser is the resolver for the deleteUser field.
func (r *mutationResolver) DeleteUser(ctx context.Context, id string) (*domain.User, error) {
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}

	// Fetch the user before deleting to return it
	user, err := r.UserService.GetUser(parsedID)
	if err != nil {
		return nil, err
	}

	err = r.UserService.DeleteUser(parsedID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Hello is the resolver for the hello field.
func (r *queryResolver) Hello(ctx context.Context) (*string, error) {
	s := "Hello World Updated!"
	return &s, nil
}

// User is the resolver for the user field.
func (r *queryResolver) User(ctx context.Context, id string) (*domain.User, error) {
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}
	return r.UserService.GetUser(parsedID)
}

// Users - Resolver cho GraphQL query users(cursor: ID, limit: Int)
// Lấy danh sách users với cursor-based pagination
func (r *queryResolver) Users(ctx context.Context, cursor *string, limit *int) (*SearchUsersResult, error) {
	// Xử lý optional cursor parameter
	var parsedCursor int64 = 0
	if cursor != nil {
		var err error
		parsedCursor, err = strconv.ParseInt(*cursor, 10, 64)
		if err != nil {
			return nil, err
		}
	}

	// Xử lý optional limit parameter với default value
	parsedLimit := 20 // Default page size
	if limit != nil {
		parsedLimit = *limit
	}

	// Gọi UserService để lấy paginated data
	users, nextCursor, hasMore, err := r.UserService.GetUsers(parsedCursor, parsedLimit)
	if err != nil {
		return nil, err
	}

	// Convert []domain.User thành []*domain.User cho GraphQL schema
	// GraphQL schema định nghĩa data: [User] (slice of pointers)
	resultUsers := make([]*domain.User, len(users))
	for i := range users {
		resultUsers[i] = &users[i]
	}

	// Convert int64 nextCursor thành *string cho GraphQL ID type
	var nextCursorStr *string
	if nextCursor != 0 {
		str := strconv.FormatInt(nextCursor, 10)
		nextCursorStr = &str
	}

	// Trả về SearchUsersResult theo GraphQL schema
	return &SearchUsersResult{
		Data:       resultUsers,         // Danh sách users trong page hiện tại
		NextCursor: nextCursorStr,      // Cursor cho page tiếp theo
		HasMore:    &hasMore,           // Flag cho biết còn data không
	}, nil
}

// SearchUsers is the resolver for the searchUsers field.
func (r *queryResolver) SearchUsers(ctx context.Context, email *string, name *string, cursor *string, limit *int) (*SearchUsersResult, error) {
	// This resolver will need to be implemented based on your UserService's search functionality.
	// For now, it's a placeholder.

	// You'll need to add a SearchUsers method to your UserService and UserRepository.
	// The current UserService only has GetUsers, which is a simple pagination.
	// The Node.js searchUsers has more complex criteria.

	// For demonstration, let's just call GetUsers for now.
	var parsedCursor int64 = 0
	if cursor != nil {
		var err error
		parsedCursor, err = strconv.ParseInt(*cursor, 10, 64)
		if err != nil {
			return nil, err
		}
	}

	parsedLimit := 20 // Default limit
	if limit != nil {
		parsedLimit = *limit
	}

	users, nextCursor, hasMore, err := r.UserService.GetUsers(parsedCursor, parsedLimit)
	if err != nil {
		return nil, err
	}

	resultUsers := make([]*domain.User, len(users))
	for i := range users {
		resultUsers[i] = &users[i]
	}

	var nextCursorStr *string
	if nextCursor != 0 {
		str := strconv.FormatInt(nextCursor, 10)
		nextCursorStr = &str
	}

	return &SearchUsersResult{
		Data:       resultUsers,
		NextCursor: nextCursorStr,
		HasMore:    &hasMore,
	}, nil
}

// ID is the resolver for the id field.
func (r *userResolver) ID(ctx context.Context, obj *domain.User) (string, error) {
	return strconv.FormatInt(obj.ID, 10), nil
}

// CreatedAt is the resolver for the createdAt field.
func (r *userResolver) CreatedAt(ctx context.Context, obj *domain.User) (*string, error) {
	s := obj.CreatedAt.String()
	return &s, nil
}

// UpdatedAt is the resolver for the updatedAt field.
func (r *userResolver) UpdatedAt(ctx context.Context, obj *domain.User) (*string, error) {
	s := obj.UpdatedAt.String()
	return &s, nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

// User returns UserResolver implementation.
func (r *Resolver) User() UserResolver { return &userResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type userResolver struct{ *Resolver }

// !!! WARNING !!!
// The code below was going to be deleted when updating resolvers. It has been copied here so you have
// one last chance to move it out of harms way if you want. There are two reasons this happens:
//  - When renaming or deleting a resolver the old code will be put in here. You can safely delete
//    it when you're done.
//  - You have helper methods in this file. Move them out to keep these resolver files clean.
/*
	type Resolver struct {
	UserService usecase.UserService
}
*/

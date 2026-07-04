package mysql

import (
	"context"
	"fmt"
	"store-go/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type UserStore struct {
	db *sqlx.DB
}

func (u UserStore) List(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	err := u.db.SelectContext(ctx, &users, "SELECT id, name, email, password, created_at, updated_at FROM users")
	if err != nil {
		return nil, fmt.Errorf("list users error: %v", err)
	}
	return users, nil
}
func (u UserStore) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	err := u.db.GetContext(ctx, &user, "SELECT id, name, email, password, created_at, updated_at FROM users WHERE id=?", id)
	if err != nil {
		return nil, fmt.Errorf("get user by ID %s error: %v", id, err)
	}
	return &user, nil
}
func (u UserStore) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := u.db.GetContext(ctx, &user, "SELECT id, name, email, password, created_at, updated_at FROM users WHERE email=?", email)
	if err != nil {
		return nil, fmt.Errorf("get user by email %s error: %v", email, err)
	}
	return &user, nil
}
func (u UserStore) Create(ctx context.Context, user *domain.User) error {
	if user.ID == "" {
		user.ID = uuid.NewString()
	}
	_, err := u.db.ExecContext(ctx,
		`INSERT INTO users (id, name, email, password) VALUES (?, ?, ?, ?)`,
		user.ID, user.Name, user.Email, user.Password)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}
func (u UserStore) Update(ctx context.Context, user *domain.User) error {
	_, err := u.db.ExecContext(ctx,
		`UPDATE users SET name = ?, email = ?, password = ? WHERE id = ?`,
		user.Name, user.Email, user.Password, user.ID)
	if err != nil {
		return fmt.Errorf("update user %s: %w", user.ID, err)
	}
	return nil
}
func (u UserStore) Delete(ctx context.Context, id string) error {
	_, err := u.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete user %s: %w", id, err)
	}
	return nil
}
func (u UserStore) GetRoles(ctx context.Context, userID string) ([]domain.Role, error) {
	var roles []domain.Role
	err := u.db.SelectContext(ctx, &roles,
		`SELECT r.id, r.name FROM roles r
		 JOIN user_roles ur ON ur.role_id = r.id
		 WHERE ur.user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("get roles for user %s: %w", userID, err)
	}
	return roles, nil
}
func (u UserStore) AssignRole(ctx context.Context, userID string, roleID string) error {
	_, err := u.db.ExecContext(ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)`, userID, roleID)
	if err != nil {
		return fmt.Errorf("assign role %s to user %s: %w", roleID, userID, err)
	}
	return nil
}

func (u UserStore) RemoveRole(ctx context.Context, userID string, roleID string) error {
	_, err := u.db.ExecContext(ctx,
		`DELETE FROM user_roles WHERE user_id = ? AND role_id = ?`, userID, roleID)
	if err != nil {
		return fmt.Errorf("remove role %s from user %s: %w", roleID, userID, err)
	}
	return nil
}

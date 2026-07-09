package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"store-go/internal/domain"

	"github.com/go-sql-driver/mysql"
)

func (u *UserStore) List(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	err := u.db.SelectContext(ctx, &users, "SELECT id, name, email, password, created_at, updated_at FROM users")
	if err != nil {
		return nil, fmt.Errorf("list users error: %w", err)
	}
	return users, nil
}
func (u *UserStore) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	err := u.db.GetContext(ctx, &user, "SELECT id, name, email, password, created_at, updated_at FROM users WHERE id=?", id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get user by ID %s error: %w", id, err)
	}
	return &user, nil
}
func (u *UserStore) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := u.db.GetContext(ctx, &user, "SELECT id, name, email, password, created_at, updated_at FROM users WHERE email=?", email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get user by email %s error: %w", email, err)
	}
	return &user, nil
}
func (u *UserStore) Create(ctx context.Context, user *domain.User) error {
	_, err := u.db.NamedExecContext(ctx,
		`INSERT INTO users (id, name, email, password) VALUES (:id, :name, :email, :password)`,
		user)
	if err != nil {
		var mySQLErr *mysql.MySQLError
		if errors.As(err, &mySQLErr) && mySQLErr.Number == 1062 {
			return domain.ErrAlreadyExists
		}
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// UserStore.Update
func (u *UserStore) Update(ctx context.Context, user *domain.User) error {
	_, err := u.db.NamedExecContext(ctx, `UPDATE users SET name=:name, email=:email, password=:password WHERE id=:id`, user)
	if err != nil {
		var mySQLErr *mysql.MySQLError
		if errors.As(err, &mySQLErr) && mySQLErr.Number == 1062 {
			return domain.ErrAlreadyExists
		}
		return fmt.Errorf("update user %s: %w", user.ID, err)
	}
	return nil
}
func (u *UserStore) Delete(ctx context.Context, id string) error {
	res, err := u.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete user %s: %w", id, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error delete user %s: %w", id, err)
	}

	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (u *UserStore) GetRoles(ctx context.Context, userID string) ([]domain.Role, error) {
	var roles []domain.Role
	err := u.db.SelectContext(ctx, &roles,
		`SELECT r.id, r.name FROM roles r
		 JOIN user_roles ur ON ur.role_id = r.id
		 WHERE ur.user_id = ?`, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get roles for user %s: %w", userID, err)
	}
	return roles, nil
}
func (u *UserStore) AssignRole(ctx context.Context, userID string, roleID string) error {
	_, err := u.db.NamedExecContext(ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES (:user_id, :role_id)`,
		map[string]interface{}{
			"user_id": userID,
			"role_id": roleID,
		})
	if err != nil {
		var mySQLErr *mysql.MySQLError
		if errors.As(err, &mySQLErr) && mySQLErr.Number == 1062 {
			return domain.ErrAlreadyExists
		}
		return fmt.Errorf("assign role %s to user %s: %w", roleID, userID, err)
	}
	return nil
}

func (u *UserStore) RemoveRole(ctx context.Context, userID string, roleID string) error {
	res, err := u.db.ExecContext(ctx,
		`DELETE FROM user_roles WHERE user_id = ? AND role_id = ?`, userID, roleID)
	if err != nil {
		return fmt.Errorf("remove role %s from user %s: %w", roleID, userID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error delete user %s role %s: %w", userID, roleID, err)
	}

	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (u *UserStore) CreateSession(ctx context.Context, s *domain.Session) (*domain.Session, error) {
	_, err := u.db.NamedExecContext(ctx,
		`INSERT INTO sessions (id, email, refresh_token, is_revoked, expires_at)
		 VALUES (:id, :email, :refresh_token, :is_revoked, :expires_at)`, s)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return s, nil
}
func (u *UserStore) GetSession(ctx context.Context, sessionID string) (*domain.Session, error) {
	var session domain.Session
	err := u.db.GetContext(ctx, &session,
		"SELECT id, email, refresh_token, is_revoked, expires_at FROM sessions WHERE id=?", sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get session %s: %w", sessionID, err)
	}
	return &session, nil
}
func (u *UserStore) RevokeSession(ctx context.Context, sessionID string) error {
	res, err := u.db.ExecContext(ctx, "UPDATE sessions SET is_revoked=1 WHERE id=? and is_revoked=0", sessionID)
	if err != nil {
		return fmt.Errorf("revoke session %s: %w", sessionID, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("revoke session %s: %w", sessionID, err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (u *UserStore) DeleteSession(ctx context.Context, sessionID string) error {
	res, err := u.db.ExecContext(ctx, "DELETE FROM sessions WHERE id=?", sessionID)
	if err != nil {
		return fmt.Errorf("delete session %s: %w", sessionID, err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete session %s: %w", sessionID, err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

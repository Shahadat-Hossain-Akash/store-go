package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"store-go/internal/domain"

	"github.com/go-sql-driver/mysql"
)

func (r *RoleStore) List(ctx context.Context) ([]domain.Role, error) {
	var roles []domain.Role

	err := r.db.SelectContext(ctx, &roles, "SELECT * from roles")

	if err != nil {
		return nil, fmt.Errorf("list roles error: %w", err)
	}
	return roles, nil
}

func (r *RoleStore) GetByID(ctx context.Context, id string) (*domain.Role, error) {
	var userRole domain.Role
	err := r.db.GetContext(ctx, &userRole, "SELECT * FROM roles WHERE id=?", id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get role by ID %s error: %w", id, err)
	}
	return &userRole, nil
}

func (r *RoleStore) Create(ctx context.Context, role *domain.Role) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO roles (id,name) VALUES (?, ?)", role.ID, role.Name)

	var mySQLErr *mysql.MySQLError
	if err != nil {
		if errors.As(err, &mySQLErr) && mySQLErr.Number == 1062 {
			return domain.ErrAlreadyExists
		}
		return fmt.Errorf("create role error: %w", err)
	}
	return nil
}

func (r *RoleStore) Update(ctx context.Context, role *domain.Role) error {
	res, err := r.db.ExecContext(ctx, "UPDATE roles SET name=? WHERE id=?", role.Name, role.ID)
	if err != nil {
		return fmt.Errorf("update role %s: %w", role.ID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update role %s: %w", role.ID, err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *RoleStore) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM roles WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete role %s: %w", id, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete role %s: %w", id, err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

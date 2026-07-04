package mysql

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"store-go/internal/domain"
)

type RoleStore struct {
	db *sqlx.DB
}

func (r RoleStore) List(ctx context.Context) ([]domain.Role, error) {
	var roles []domain.Role

	err := r.db.SelectContext(ctx, &roles, "SELECT * from roles")

	if err != nil {
		return nil, fmt.Errorf("list roles error: %v", err)
	}
	return roles, nil
}

func (r RoleStore) GetByID(ctx context.Context, id string) (*domain.Role, error) {
	var userRole domain.Role
	err := r.db.GetContext(ctx, &userRole, "SELECT * FROM roles WHERE id=?", id)

	if err != nil {
		return nil, fmt.Errorf("got id %s error %v:", id, err)
	}
	return &userRole, nil
}

func (r RoleStore) GetByName(ctx context.Context, name string) (*domain.Role, error) {
	var userName domain.Role
	err := r.db.GetContext(ctx, &userName, "SELECT * FROM roles WHERE email=?", name)

	if err != nil {
		return nil, fmt.Errorf("got name %s error %v:", name, err)
	}
	return &userName, nil
}

func (r RoleStore) Create(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	_, err := r.db.ExecContext(ctx, "INSERT INTO roles (id,name) VALUES (?, ?)", role.ID, role.Name)
	if err != nil {
		return nil, fmt.Errorf("create role error: %v", err)
	}
	return role, nil
}

func (r RoleStore) Update(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	res, err := r.db.ExecContext(ctx, "UPDATE roles SET name=? WHERE id=?", role.Name, role.ID)
	if err != nil {
		return nil, fmt.Errorf("update role %s: %w", role.ID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("update role %s: %w", role.ID, err)
	}
	if rows == 0 {
		return nil, fmt.Errorf("role %s not found", role.ID)
	}

	return role, nil
}

func (r RoleStore) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM roles WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete roles %s: %w", id, err)
	}
	return nil
}

package service

import (
	"context"
	"store-go/internal/domain"
	"strings"
)

type RoleService struct {
	roleRepo domain.RoleRepository
}

func NewRoleService(roleRepo domain.RoleRepository) *RoleService {
	return &RoleService{roleRepo: roleRepo}
}

func (s *RoleService) CreateRole(ctx context.Context, role *domain.Role) error {
	role.ID = strings.ToLower(strings.TrimSpace(role.ID))
	role.Name = strings.TrimSpace(role.Name)

	if role.ID == "" || role.Name == "" {
		return domain.ErrInvalidInput
	}
	return s.roleRepo.Create(ctx, role)
}
func (s *RoleService) GetRoleByID(ctx context.Context, id string) (*domain.Role, error) {
	return s.roleRepo.GetByID(ctx, id)
}
func (s *RoleService) ListRoles(ctx context.Context) ([]domain.Role, error) {
	return s.roleRepo.List(ctx)
}
func (s *RoleService) UpdateRole(ctx context.Context, role *domain.Role) error {
	return s.roleRepo.Update(ctx, role)
}
func (s *RoleService) DeleteRole(ctx context.Context, id string) error {
	return s.roleRepo.Delete(ctx, id)
}

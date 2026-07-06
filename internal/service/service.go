package service

import "store-go/internal/adapter"

type Service struct {
	User *UserService
	Role *RoleService
}

func NewService(store adapter.Store) *Service {
	return &Service{
		User: NewUserService(store.User()),
		Role: NewRoleService(store.Role()),
	}
}

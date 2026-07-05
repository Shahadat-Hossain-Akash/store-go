package adapter

import (
	"fmt"

	"store-go/internal/adapter/mysql"
	"store-go/internal/config"
	"store-go/internal/domain"
)

type Store interface {
	User() domain.UserRepository
	Role() domain.RoleRepository
	Close() error
}

func New(cfg config.Config) (Store, error) {
	switch cfg.DBDriver {
	case "mysql":
		return mysql.New(cfg)
	default:
		return nil, fmt.Errorf("unsupported driver: %s", cfg.DBDriver)
	}
}

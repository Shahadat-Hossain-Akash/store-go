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

type mysqlStore struct {
	*mysql.Store
}

func New(cfg config.Config) (Store, error) {
	switch cfg.DBDriver {
	case "mysql":
		store, err := mysql.New(cfg)
		if err != nil {
			return nil, err
		}
		return &mysqlStore{Store: store}, nil
	default:
		return nil, fmt.Errorf("unsupported driver: %s", cfg.DBDriver)
	}
}

package mysql

import "github.com/jmoiron/sqlx"

type baseStore struct {
	db *sqlx.DB
}

type UserStore struct {
	baseStore
}

type RoleStore struct {
	baseStore
}

func NewUserStore(db *sqlx.DB) *UserStore {
	return &UserStore{baseStore: baseStore{db: db}}
}

func NewRoleStore(db *sqlx.DB) *RoleStore {
	return &RoleStore{baseStore: baseStore{db: db}}
}

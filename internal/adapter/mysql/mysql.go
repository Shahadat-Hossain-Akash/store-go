package mysql

import (
	"net"
	"store-go/db"
	"store-go/internal/config"
	"store-go/internal/domain"

	"github.com/jmoiron/sqlx"

	driver "github.com/go-sql-driver/mysql"
)

type Store struct {
	db   *sqlx.DB
	user *UserStore
	role *RoleStore
}

func New(cfg config.Config) (*Store, error) {
	dsn := cfg.DBDSN

	if dsn == "" {
		dsn = buildDSN(cfg)
	}

	db, err := db.Connect(cfg.DBDriver, dsn)
	if err != nil {
		return nil, err
	}

	return &Store{db: db, user: &UserStore{db: db}, role: &RoleStore{db: db}}, nil

}

func buildDSN(cfg config.Config) string {
	c := driver.Config{
		User:                 cfg.DBUser,
		Passwd:               cfg.DBPassword,
		Net:                  "tcp",
		Addr:                 net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		DBName:               cfg.DBName,
		ParseTime:            true,
		AllowNativePasswords: true,
	}

	return c.FormatDSN()
}

func (s *Store) User() domain.UserRepository {
	return s.user
}

func (s *Store) Role() domain.RoleRepository {
	return s.role
}

func (s *Store) Close() error {
	return s.db.Close()
}

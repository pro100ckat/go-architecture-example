package postgres

import (
	"database/sql"
)

type Config struct {
}

func NewConnection(cfg Config) (*sql.DB, error) {
	return nil, nil
}

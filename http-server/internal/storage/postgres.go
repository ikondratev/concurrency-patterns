package storage

import (
	"context"
	"database/sql"
	"time"

	"github.com/kilia/http-example/internal/settings"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Db struct {
	adapter  *sql.DB
	settings *settings.Settings
}

func NewPg(s *settings.Settings) (*Db, error) {
	db, err := sql.Open("pgx", s.Db.Url)
	if err != nil {
		return nil, ErrOpenStorage
	}

	db.SetConnMaxIdleTime(time.Duration(s.Db.MaxLifeTime))
	db.SetMaxIdleConns(int(s.Db.MaxIdleConnection))
	db.SetConnMaxLifetime(time.Duration(s.Db.MaxLifeTime) * time.Minute)
	db.SetMaxOpenConns(int(s.Db.OpenConnection))

	pingCtx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(s.Db.StartDelay)  * time.Second,
	)
	defer cancel()
	
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, ErrTimeoutOpenStorage
	}

	return &Db{
		adapter: db, 
		settings: s,
	}, nil
}

func (d *Db) Stop() error {
	if err := d.adapter.Close(); err != nil {
		return ErrCloseDb
	}

	return nil
}
package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"timetablerapi/overview"
	"timetablerapi/registrar"
)

const base10 = 10

type Services struct {
	Events    EventsLog
	Overview  overview.Overview
	Registrar registrar.Registrar
}

var (
	errInitServices = errors.New("failed init services")
)

var countTableByNameQuery string

func init() {
	mode := os.Getenv("DATABASE_MODE")
	switch mode {
	case "postgres":
		countTableByNameQuery = countTableByNameQueryPg
	case "sqlite3", "":
		countTableByNameQuery = countTableByNameQuerySqlite3
	default:
		panic(fmt.Errorf("%w: not recognized db mode", errInitServices))
	}
}

func NewServices(ctx context.Context) (*Services, error) {
	dbConn := os.Getenv("DATABASE_URL")
	db, openErr := openDBConnect(dbConn)
	if openErr != nil {
		return nil, fmt.Errorf("%w: %w", errInitServices, openErr)
	}
	if pingErr := db.PingContext(ctx); pingErr != nil {
		return nil, fmt.Errorf("%w: %w", errInitServices, pingErr)
	}
	dm := &dbMigrate{db, countTableByNameQuery}
	or, orErr := newOverviewRepo(ctx, db, dm)
	if orErr != nil {
		return nil, orErr
	}
	kf, kgoErr := newKgoClient(ctx)
	if kgoErr != nil {
		return nil, fmt.Errorf("%w: %w", errInitServices, kgoErr)
	}
	rr, rrErr := newRegistrarRepo(ctx, db, dm, kf)
	if rrErr != nil {
		return nil, rrErr
	}
	return &Services{
		EventsLog{},
		overview.Overview{Repo: or},
		registrar.Registrar{Repo: rr},
	}, nil
}

func openDBConnect(dsn string) (db *sql.DB, err error) {
	mode := os.Getenv("DATABASE_MODE")
	switch mode {
	case "postgres":
		db, err = sql.Open("postgres", dsn)
	case "sqlite3", "":
		db, err = sql.Open("sqlite3", dsn)
	default:
		panic(fmt.Errorf("%w: not recognized db mode", errInitServices))
	}
	if err != nil {
		return nil, fmt.Errorf("open db connect: %w", err)
	}

	return db, nil
}

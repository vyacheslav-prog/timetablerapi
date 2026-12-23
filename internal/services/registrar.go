package services

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	performersSchema = `
		create table if not exists "performers" (
			"id" text primary key,
			"created_at" timestamp default current_timestamp,
			"name" text
		);
	`
	tasksSchema = `
		create table if not exists "tasks" (
			"id" text primary key,
			"created_at" timestamp default current_timestamp,
			"name" text,
			"from" text,
			"to" text
		);
	`
)

type registrarRepo struct {
	db *sql.DB
	kf *kgo.Client
}

func (rr registrarRepo) SaveEvent(ctx context.Context, event uint) error {
	var val []byte
	val = strconv.AppendUint(val, uint64(event), base10)
	rec := kgo.Record{Value: val}
	if err := rr.kf.ProduceSync(ctx, &rec).FirstErr(); err != nil {
		return fmt.Errorf("failed for storing an event: %w", err)
	}
	return nil
}

func (rr registrarRepo) SaveAndIdentifyPerformer(ctx context.Context, name string) (string, error) {
	uid, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("failed for generating a performer identity: %w", err)
	}
	id := uid.String()
	_, err = rr.db.ExecContext(ctx, "insert into performers (\"id\", \"name\") values ($1, $2)", id, name)
	if err != nil {
		return "", fmt.Errorf("failed for storing a performer: %w", err)
	}
	return id, nil
}

func (rr registrarRepo) SaveAndIdentifyTask(ctx context.Context, name, from, to string) (string, error) {
	uid, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("failed for generating a task identity: %w", err)
	}
	id := uid.String()
	_, err = rr.db.ExecContext(ctx, "insert into tasks (\"id\", \"name\", \"from\", \"to\") values ($1, $2, $3, $4)", id, name, from, to)
	if err != nil {
		return "", fmt.Errorf("failed for storing a task: %w", err)
	}
	return id, nil
}

func newRegistrarRepo(ctx context.Context, db *sql.DB, dm *dbMigrate, kf *kgo.Client) (*registrarRepo, error) {
	err := dm.byScheme(ctx, performersSchema, "performers")
	if err != nil {
		return nil, err
	}
	err = dm.byScheme(ctx, tasksSchema, "tasks")
	if err != nil {
		return nil, err
	}
	return &registrarRepo{db: db, kf: kf}, nil
}

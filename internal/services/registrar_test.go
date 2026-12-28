package services

import (
	"database/sql"
	"os"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
)

func TestIdentifiesPerformerForAdding(t *testing.T) {
	db, closeDB := openDBConnectForTest(t)
	defer closeDB()
	repo, migrErr := newRegistrarRepo(t.Context(), db, &dbMigrate{db, countTableByNameQuery}, nil)
	if migrErr != nil {
		t.Error("couldn't migrate for registrar repo:", migrErr)
		return
	}
	id, repoErr := repo.SaveAndIdentifyPerformer(t.Context(), "John")
	if repoErr != nil {
		t.Error("couldn't identify new performer:", repoErr)
		return
	}
	if id == "" {
		t.Error("identity must be not empty string")
		return
	}
	existsRow := db.QueryRowContext(t.Context(), "select id from performers where id = $1", id)
	if rowErr := existsRow.Err(); rowErr != nil {
		t.Error("couldn't check existing for a saved performer:", rowErr)
	}
	var ids string
	scanErr := existsRow.Scan(&ids)
	if scanErr != nil {
		t.Error("couldn't check existing for a saved performer:", scanErr)
	}
}

func TestIdentifiesTaskWhenIsSaved(t *testing.T) {
	db, closeDB := openDBConnectForTest(t)
	defer closeDB()
	repo, migrErr := newRegistrarRepo(t.Context(), db, &dbMigrate{db, countTableByNameQuery}, nil)
	if migrErr != nil {
		t.Error("couldn't migrate for registrar repo:", migrErr)
		return
	}
	id, repoErr := repo.SaveAndIdentifyTask(t.Context(), "Do it", "08:00", "08:30")
	if repoErr != nil {
		t.Error("couldn't identify new task:", repoErr)
		return
	}
	if id == "" {
		t.Error("identity must be not empty string")
		return
	}
	existsRow := db.QueryRowContext(t.Context(), "select id from tasks where id = $1", id)
	if rowErr := existsRow.Err(); rowErr != nil {
		t.Error("couldn't check existing for a saved task:", rowErr)
	}
	var ids string
	scanErr := existsRow.Scan(&ids)
	if scanErr != nil {
		t.Error("couldn't check existing for a saved task:", scanErr)
	}
}

func TestSavesEvent(t *testing.T) {
	db, closeDB := openDBConnectForTest(t)
	defer closeDB()
	var client *kgo.Client
	repo, migrErr := newRegistrarRepo(t.Context(), db, &dbMigrate{db, countTableByNameQuery}, client)
	if migrErr != nil {
		t.Error("couldn't migrate for registrar repo:", migrErr)
		return
	}
	err := repo.SaveEvent(t.Context(), uint(111))
	if err != nil {
		t.Error("couldn't save for event:", err)
	}
}

type closeDBConnectFunc func()

func openDBConnectForTest(t *testing.T) (*sql.DB, closeDBConnectFunc) {
	db, err := openDBConnect(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal("failed open connection to database:", err)
	}
	return db, func() {
		if err = db.Close(); err != nil {
			t.Error("failed close connection to database:", err)
		}
	}
}

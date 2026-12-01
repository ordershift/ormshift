package migrations

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/ordershift/ormshift/v2/errs"
)

func TestRecorderDriver(t *testing.T) {
	recorder := &commandRecorder{}
	db := sql.OpenDB(recorderConnector{recorder: recorder})
	defer func() { _ = db.Close() }()

	if _, err := db.Exec("insert into t values (@a, $2)", sql.Named("a", 1), "x"); err != nil {
		t.Fatalf("Exec: %v", err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if _, err := tx.Exec("update t set a = 2"); err != nil {
		t.Fatalf("tx.Exec: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tx, _ = db.Begin()
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback: %v", err)
	}
	want := "insert into t values (@a, $2)\x1fa=1\x1f2=x\nupdate t set a = 2"
	if got := strings.Join(recorder.commands, "\n"); got != want {
		t.Errorf("commands = %q, want %q", got, want)
	}

	if _, err := db.Query("select 1"); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Query error = %v, want errs.ErrInvalid", err)
	}
	var n int
	if err := db.QueryRow("select 1").Scan(&n); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("QueryRow error = %v, want errs.ErrInvalid", err)
	}
	if _, err := db.Prepare("select 1"); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Prepare error = %v, want errs.ErrInvalid", err)
	}
	if _, err := (recorderConnector{}).Driver().Open(""); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Driver.Open error = %v, want errs.ErrInvalid", err)
	}
}

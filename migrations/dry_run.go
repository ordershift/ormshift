package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/schema"
)

// errQueryInDryRun is returned to a migration that reads data while its checksum is computed.
var errQueryInDryRun = errs.Invalid("query: a migration cannot read data while its checksum is computed")

// checksumOf runs Up against a database that only records commands, with a schema in which
// nothing exists, and returns the SHA-256 of the commands and their arguments. Running against an
// empty schema makes the checksum independent of the state of the real database, so the same
// migration always has the same checksum.
func (m *Migrator) checksumOf(migration Migration) (string, error) {
	recorder := &commandRecorder{}
	dryDB := sql.OpenDB(recorderConnector{recorder: recorder})
	defer func() { _ = dryDB.Close() }()

	previous := m.current
	m.current = m.database.WithExecutor(dryDB, schema.NewEmptyDBSchema())
	defer func() { m.current = previous }()

	if err := migration.Up(m); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(strings.Join(recorder.commands, "\n")))
	return hex.EncodeToString(sum[:]), nil
}

type commandRecorder struct {
	commands []string
}

func (r *commandRecorder) record(query string, args []driver.NamedValue) {
	var b strings.Builder
	b.WriteString(query)
	for _, arg := range args {
		name := arg.Name
		if name == "" {
			name = fmt.Sprint(arg.Ordinal)
		}
		fmt.Fprintf(&b, "\x1f%s=%v", name, arg.Value)
	}
	r.commands = append(r.commands, b.String())
}

// recorderConnector, recorderConn and recorderTx form a database/sql driver that records every
// Exec and fails every Query. It is opened with sql.OpenDB, so it is never registered globally.
type recorderConnector struct {
	recorder *commandRecorder
}

func (c recorderConnector) Connect(context.Context) (driver.Conn, error) {
	return recorderConn(c), nil
}

func (c recorderConnector) Driver() driver.Driver {
	return recorderDriver{}
}

type recorderDriver struct{}

func (recorderDriver) Open(string) (driver.Conn, error) {
	return nil, errs.Invalid("open: the dry-run driver is only used through its connector")
}

type recorderConn struct {
	recorder *commandRecorder
}

func (c recorderConn) Prepare(string) (driver.Stmt, error) {
	return nil, errQueryInDryRun
}

func (c recorderConn) Close() error { return nil }

func (c recorderConn) Begin() (driver.Tx, error) { return recorderTx{}, nil }

func (c recorderConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.recorder.record(query, args)
	return driver.RowsAffected(0), nil
}

func (c recorderConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return nil, errQueryInDryRun
}

// CheckNamedValue accepts any argument: nothing is sent to a database.
func (c recorderConn) CheckNamedValue(*driver.NamedValue) error { return nil }

type recorderTx struct{}

func (recorderTx) Commit() error   { return nil }
func (recorderTx) Rollback() error { return nil }

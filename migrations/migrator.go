package migrations

import (
	"database/sql"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/schema"
)

type Migrator struct {
	database          *ormshift.Database
	config            *MigratorConfig
	migrations        []Migration
	appliedMigrations map[string]string  // name -> checksum ("" when applied before checksums existed)
	current           *ormshift.Database // bound to the running transaction or dry run; nil otherwise
}

func NewMigrator(database *ormshift.Database, config *MigratorConfig) (*Migrator, error) {
	if database == nil {
		err := errs.Nil("database")
		return nil, failedToMigrate(err)
	}
	if config == nil {
		err := errs.Nil("migrator config")
		return nil, failedToMigrate(err)
	}

	appliedMigrations, err := getAppliedMigrations(database, config)
	if err != nil {
		err := errs.FailedTo("get applied migration names", err)
		return nil, failedToMigrate(err)
	}

	return &Migrator{
		database:          database,
		config:            config,
		migrations:        []Migration{},
		appliedMigrations: appliedMigrations,
	}, nil
}

func failedToMigrate(err error) error {
	return errs.FailedTo("migrate", err)
}

func (m *Migrator) Add(migration Migration) {
	migrationName := nameOf(migration)
	contains := slices.ContainsFunc(m.migrations, func(m Migration) bool {
		name := nameOf(m)
		return strings.EqualFold(migrationName, name)
	})
	if !contains {
		m.migrations = append(m.migrations, migration)
	}
}

// ApplyAllMigrations applies, in order, the migrations not applied yet. Each one runs inside its
// own transaction (unless the config says WithoutTransactions), together with the record of the
// migration and its checksum, so a failing migration leaves no trace.
func (m *Migrator) ApplyAllMigrations() error {
	for _, migration := range m.migrations {
		migrationName := nameOf(migration)
		if m.isApplied(migrationName) {
			continue
		}
		// A migration that fails in the dry run (e.g. one that reads data) gets no checksum: the real
		// run below still applies it, or reports its error.
		checksum, _ := m.checksumOf(migration)
		err := m.run(func() error {
			if err := migration.Up(m); err != nil {
				return errs.FailedTo(fmt.Sprintf("apply migration %q", migrationName), err)
			}
			if err := m.recordAppliedMigration(migrationName, checksum); err != nil {
				return errs.FailedTo(fmt.Sprintf("record applied migration %q", migrationName), err)
			}
			return nil
		})
		if err != nil {
			return err
		}
		m.appliedMigrations[migrationName] = checksum
	}
	return nil
}

// RevertLastAppliedMigration runs Down of the last applied migration, in list order, and deletes
// its record, inside a transaction unless the config says WithoutTransactions.
func (m *Migrator) RevertLastAppliedMigration() error {
	for i := len(m.migrations) - 1; i >= 0; i-- {
		migration := m.migrations[i]
		migrationName := nameOf(migration)
		if !m.isApplied(migrationName) {
			continue
		}
		err := m.run(func() error {
			if err := migration.Down(m); err != nil {
				return errs.FailedTo(fmt.Sprintf("revert migration %q", migrationName), err)
			}
			if err := m.deleteAppliedMigration(migrationName); err != nil {
				return errs.FailedTo(fmt.Sprintf("delete applied migration %q", migrationName), err)
			}
			return nil
		})
		if err != nil {
			return err
		}
		delete(m.appliedMigrations, migrationName)
		return nil
	}
	return nil
}

// ValidateAppliedMigrations recomputes the checksum of every applied migration of the list and
// returns one error per migration whose checksum differs from the one recorded when it was
// applied, i.e. a migration that was changed afterwards (issue #10). Migrations applied before
// checksums existed have none and are not checked. The caller decides what to do with the
// errors, e.g. stop the program at startup.
func (m *Migrator) ValidateAppliedMigrations() []error {
	var problems []error
	for _, migration := range m.AppliedMigrations() {
		migrationName := nameOf(migration)
		recorded := m.appliedMigrations[migrationName]
		if recorded == "" {
			continue
		}
		label := fmt.Sprintf("validate migration %q", migrationName)
		checksum, err := m.checksumOf(migration)
		if err != nil {
			problems = append(problems, errs.FailedTo(label, err))
			continue
		}
		if checksum != recorded {
			problems = append(problems, errs.FailedTo(label, errs.Invalid("checksum: the migration changed after it was applied")))
		}
	}
	return problems
}

// Database is the database a migration works on. While Up or Down runs inside a transaction, its
// SQLExecutor and DBSchema go through that transaction: use them, not Database().DB().
func (m *Migrator) Database() *ormshift.Database {
	if m.current != nil {
		return m.current
	}
	return m.database
}

func (m *Migrator) Migrations() []Migration {
	return m.migrations
}

func (m *Migrator) AppliedMigrations() []Migration {
	migrations := []Migration{}
	for _, migration := range m.Migrations() {
		if m.isApplied(nameOf(migration)) {
			migrations = append(migrations, migration)
		}
	}
	return migrations
}

func (m *Migrator) isApplied(migrationName string) bool {
	_, exists := m.appliedMigrations[migrationName]
	return exists
}

// run calls step inside a transaction (or directly, WithoutTransactions), with Database() bound
// to that transaction while it runs.
func (m *Migrator) run(step func() error) error {
	if !m.config.UsesTransactions() {
		return step()
	}
	tx, err := m.database.DB().Begin()
	if err != nil {
		return errs.FailedTo("begin migration transaction", err)
	}
	m.current = m.database.WithExecutor(tx, m.database.DBSchema().WithQuerier(tx))
	defer func() { m.current = nil }()
	if err := step(); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return errs.FailedTo("commit migration transaction", err)
	}
	return nil
}

func (m *Migrator) recordAppliedMigration(migrationName, checksum string) error {
	q, p := m.Database().SQLBuilder().InsertWithValues(
		m.config.table,
		ormshift.ColumnsValues{
			m.config.nameCol:      migrationName,
			m.config.appliedAtCol: time.Now().UTC(),
			m.config.checksumCol:  checksum,
		},
	)
	_, err := m.Database().SQLExecutor().Exec(q, p...)
	return err
}

func (m *Migrator) deleteAppliedMigration(migrationName string) error {
	q, p := m.Database().SQLBuilder().DeleteWithValues(
		m.config.table,
		ormshift.ColumnsValues{
			m.config.nameCol: migrationName,
		},
	)
	_, err := m.Database().SQLExecutor().Exec(q, p...)
	return err
}

// getAppliedMigrations returns the applied migration names and their checksums ("" when the
// migration was applied before checksums existed).
func getAppliedMigrations(database *ormshift.Database, config *MigratorConfig) (applied map[string]string, err error) {
	err = ensureMigrationsTableExists(database, config)
	if err != nil {
		return nil, err
	}

	q, p := database.SQLBuilder().SelectWith(ormshift.SelectParams{
		Table:   config.table,
		Columns: []string{config.nameCol, config.checksumCol},
		OrderBy: []ormshift.OrderBy{ormshift.Asc(config.nameCol)},
	})
	migrationsRows, err := database.SQLExecutor().Query(q, p...)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := migrationsRows.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	applied = map[string]string{}
	for migrationsRows.Next() {
		var migrationName string
		var checksum sql.NullString
		if err = migrationsRows.Scan(&migrationName, &checksum); err != nil {
			return nil, err
		}
		applied[migrationName] = checksum.String
	}
	return applied, migrationsRows.Err()
}

// ensureMigrationsTableExists creates the control table, or adds the checksum column to a table
// created by an older version.
func ensureMigrationsTableExists(database *ormshift.Database, config *MigratorConfig) error {
	migrationsTable := schema.NewTable(config.TableName())
	hasTable, err := database.DBSchema().HasTable(migrationsTable.Name())
	if err != nil {
		return err
	}
	checksumColumn := schema.NewColumnParams{Name: config.ChecksumColumn(), Type: schema.Varchar, Size: 64}
	if hasTable {
		hasChecksum, err := database.DBSchema().HasColumn(migrationsTable.Name(), config.ChecksumColumn())
		if err != nil || hasChecksum {
			return err
		}
		_, err = database.SQLExecutor().Exec(database.SQLBuilder().AlterTableAddColumn(migrationsTable.Name(), schema.NewColumn(checksumColumn)))
		return err
	}
	err = migrationsTable.AddColumns(
		schema.NewColumnParams{
			Name:    config.MigrationNameColumn(),
			Type:    schema.Varchar,
			Size:    config.MigrationNameMaxLength(),
			NotNull: true,
		},
		schema.NewColumnParams{
			Name:    config.AppliedAtColumn(),
			Type:    schema.DateTime,
			NotNull: true,
		},
		checksumColumn,
	)
	if err != nil {
		return err
	}

	if err = migrationsTable.SetPrimaryKey(config.MigrationNameColumn()); err != nil {
		return err
	}

	_, err = database.SQLExecutor().Exec(database.SQLBuilder().CreateTable(migrationsTable))
	return err
}

// nameOf returns the identity of a migration: the name of its Go type. A migration passed as a
// pointer has the same name as its value type, so &M{} and M{} are the same migration.
func nameOf(migration Migration) string {
	t := reflect.TypeOf(migration)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Name()
}

package migrations

import (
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
	appliedMigrations map[string]bool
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

	appliedMigrationNames, err := getAppliedMigrationNames(database, config)
	if err != nil {
		err := errs.FailedTo("get applied migration names", err)
		return nil, failedToMigrate(err)
	}
	appliedMigrations := make(map[string]bool, len(appliedMigrationNames))
	for _, name := range appliedMigrationNames {
		appliedMigrations[name] = true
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

func (m *Migrator) ApplyAllMigrations() error {
	for _, migration := range m.migrations {
		migrationName := nameOf(migration)
		if !m.isApplied(migrationName) {
			err := migration.Up(m)
			if err != nil {
				return errs.FailedTo(fmt.Sprintf("apply migration %q", migrationName), err)
			}
			err = m.recordAppliedMigration(migrationName)
			if err != nil {
				return errs.FailedTo(fmt.Sprintf("record applied migration %q", migrationName), err)
			}
			m.appliedMigrations[migrationName] = true
		}
	}
	return nil
}

func (m *Migrator) RevertLastAppliedMigration() error {
	for i := len(m.migrations) - 1; i >= 0; i-- {
		migration := m.migrations[i]
		migrationName := nameOf(migration)
		if m.isApplied(migrationName) {
			err := migration.Down(m)
			if err != nil {
				return errs.FailedTo(fmt.Sprintf("revert migration %q", migrationName), err)
			}
			err = m.deleteAppliedMigration(migrationName)
			if err != nil {
				return errs.FailedTo(fmt.Sprintf("delete applied migration %q", migrationName), err)
			}
			delete(m.appliedMigrations, migrationName)
			return nil
		}
	}
	return nil
}

func (m *Migrator) Database() *ormshift.Database {
	return m.database
}

func (m *Migrator) Migrations() []Migration {
	return m.migrations
}

func (m *Migrator) AppliedMigrations() []Migration {
	migrations := []Migration{}
	for _, migration := range m.Migrations() {
		name := nameOf(migration)
		if m.appliedMigrations[name] {
			migrations = append(migrations, migration)
		}
	}
	return migrations
}

func (m *Migrator) isApplied(migrationName string) bool {
	_, exists := m.appliedMigrations[migrationName]
	return exists
}

func (m *Migrator) recordAppliedMigration(migrationName string) error {
	q, p := m.database.SQLBuilder().InsertWithValues(
		m.config.table,
		ormshift.ColumnsValues{
			m.config.nameCol:      migrationName,
			m.config.appliedAtCol: time.Now().UTC(),
		},
	)
	_, err := m.database.SQLExecutor().Exec(q, p...)
	return err
}

func (m *Migrator) deleteAppliedMigration(migrationName string) error {
	q, p := m.database.SQLBuilder().DeleteWithValues(
		m.config.table,
		ormshift.ColumnsValues{
			m.config.nameCol: migrationName,
		},
	)
	_, err := m.database.SQLExecutor().Exec(q, p...)
	return err
}

func getAppliedMigrationNames(database *ormshift.Database, config *MigratorConfig) (migrationNames []string, err error) {
	err = ensureMigrationsTableExists(database, config)
	if err != nil {
		return
	}

	q, p := database.SQLBuilder().InteroperateSQLCommandWithNamedArgs(
		fmt.Sprintf(
			"select %s from %s order by %s",
			database.SQLBuilder().QuoteIdentifier(config.nameCol),
			database.SQLBuilder().QuoteIdentifier(config.table),
			database.SQLBuilder().QuoteIdentifier(config.nameCol),
		),
	)
	migrationsRows, err := database.SQLExecutor().Query(q, p...)
	if err != nil {
		return
	}
	defer func() {
		if closeErr := migrationsRows.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	for migrationsRows.Next() {
		var migrationName string
		err = migrationsRows.Scan(&migrationName)
		if err != nil {
			break
		}
		migrationNames = append(migrationNames, migrationName)
	}
	if err == nil {
		err = migrationsRows.Err()
	}
	return
}

func ensureMigrationsTableExists(database *ormshift.Database, config *MigratorConfig) error {
	migrationsTable := schema.NewTable(config.TableName())
	hasTable, err := database.DBSchema().HasTable(migrationsTable.Name())
	if err != nil || hasTable {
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

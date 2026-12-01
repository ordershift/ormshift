package migrations_test

import (
	"errors"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/migrations"
	"github.com/ordershift/ormshift/v2/schema"
)

// M100_Create_Then_Fail creates a table and then fails.
type M100_Create_Then_Fail struct{}

func (M100_Create_Then_Fail) Up(m *migrations.Migrator) error {
	db := m.Database()
	tbl := schema.NewTable("half_done")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	if _, err := db.SQLExecutor().Exec(db.SQLBuilder().CreateTable(tbl)); err != nil {
		return err
	}
	return errors.New("intentionally failed after creating a table")
}
func (M100_Create_Then_Fail) Down(*migrations.Migrator) error { return nil }

// M101_Note creates a table whose column name is configurable: the same migration
// (same type name) with another column simulates a migration edited after being applied.
type M101_Note struct {
	column   string
	readData bool // simulates an edit that makes the migration read data
}

func (n M101_Note) Up(m *migrations.Migrator) error {
	if n.readData {
		return M102_Count_Notes{}.Up(m)
	}
	db := m.Database()
	hasTable, err := db.DBSchema().HasTable("note")
	if err != nil || hasTable {
		return err
	}
	tbl := schema.NewTable("note")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: n.column, Type: schema.Varchar})
	_, err = db.SQLExecutor().Exec(db.SQLBuilder().CreateTable(tbl))
	return err
}
func (M101_Note) Down(*migrations.Migrator) error { return nil }

// M102_Count_Notes reads data, which the dry run used for checksums cannot do.
type M102_Count_Notes struct{}

func (M102_Count_Notes) Up(m *migrations.Migrator) error {
	var count int
	return m.Database().SQLExecutor().QueryRow(`select count(*) from "note"`).Scan(&count)
}
func (M102_Count_Notes) Down(*migrations.Migrator) error { return nil }

func openSQLite(t *testing.T) *ormshift.Database {
	t.Helper()
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		t.FailNow()
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func recordedChecksums(t *testing.T, db *ormshift.Database) map[string]string {
	t.Helper()
	rows, err := db.DB().Query(`select "name", coalesce("checksum", '') from "__ormshift_migrations"`)
	if !testutils.AssertNilError(t, err, "query checksums") {
		t.FailNow()
	}
	defer func() { _ = rows.Close() }()
	checksums := map[string]string{}
	for rows.Next() {
		var name, checksum string
		_ = rows.Scan(&name, &checksum)
		checksums[name] = checksum
	}
	return checksums
}

func TestFailingMigrationIsRolledBack(t *testing.T) {
	db := openSQLite(t)
	_, err := migrations.Migrate(db, migrations.NewMigratorConfig(), M100_Create_Then_Fail{})
	testutils.AssertErrorMessage(t, `failed to apply migration "M100_Create_Then_Fail": intentionally failed after creating a table`, err, "migrations.Migrate")
	testutils.AssertEqualWithLabel(t, false, testutils.NoError[bool](t)(db.DBSchema().HasTable("half_done")), "table created by the failed migration")
	testutils.AssertEqualWithLabel(t, 0, len(recordedChecksums(t, db)), "recorded migrations")
}

func TestFailingMigrationWithoutTransactionsKeepsPartialChanges(t *testing.T) {
	db := openSQLite(t)
	_, err := migrations.Migrate(db, migrations.NewMigratorConfig().WithoutTransactions(), M100_Create_Then_Fail{})
	testutils.AssertNotNilError(t, err, "migrations.Migrate")
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasTable("half_done")), "table created by the failed migration")
}

func TestMigrationChecksums(t *testing.T) {
	db := openSQLite(t)
	_, err := migrations.Migrate(db, migrations.NewMigratorConfig(), testutils.M001_Create_Table_User{}, M101_Note{column: "text"})
	if !testutils.AssertNilError(t, err, "migrations.Migrate") {
		return
	}
	checksums := recordedChecksums(t, db)
	for name, checksum := range checksums {
		testutils.AssertEqualWithLabel(t, 64, len(checksum), "len(checksum) of "+name)
	}
	if checksums["M001_Create_Table_User"] == checksums["M101_Note"] {
		t.Error("different migrations must have different checksums")
	}

	unchanged, err := migrations.Migrate(db, migrations.NewMigratorConfig(), testutils.M001_Create_Table_User{}, M101_Note{column: "text"})
	if !testutils.AssertNilError(t, err, "migrations.Migrate again") {
		return
	}
	testutils.AssertEqualWithLabel(t, 0, len(unchanged.ValidateAppliedMigrations()), "problems of unchanged migrations")

	changed, err := migrations.Migrate(db, migrations.NewMigratorConfig(), testutils.M001_Create_Table_User{}, M101_Note{column: "body"})
	if !testutils.AssertNilError(t, err, "migrations.Migrate with an edited migration") {
		return
	}
	problems := changed.ValidateAppliedMigrations()
	if !testutils.AssertEqualWithLabel(t, 1, len(problems), "problems of edited migrations") {
		return
	}
	testutils.AssertErrorMessage(t, `failed to validate migration "M101_Note": invalid checksum: the migration changed after it was applied`, problems[0], "ValidateAppliedMigrations")
	if !errors.Is(problems[0], errs.ErrInvalid) {
		t.Errorf("problem must wrap errs.ErrInvalid, got %v", problems[0])
	}
}

func TestChecksumDoesNotDependOnTheDatabaseState(t *testing.T) {
	db := openSQLite(t)
	// the table already exists, so the real Up does nothing; the checksum must still be the one
	// of creating the table, as on an empty database
	_, _ = db.SQLExecutor().Exec(`CREATE TABLE "note" ("text" TEXT)`)
	_, err := migrations.Migrate(db, migrations.NewMigratorConfig(), M101_Note{column: "text"})
	if !testutils.AssertNilError(t, err, "migrations.Migrate") {
		return
	}
	other := openSQLite(t)
	_, err = migrations.Migrate(other, migrations.NewMigratorConfig(), M101_Note{column: "text"})
	if !testutils.AssertNilError(t, err, "migrations.Migrate on an empty database") {
		return
	}
	testutils.AssertEqualWithLabel(t, recordedChecksums(t, other)["M101_Note"], recordedChecksums(t, db)["M101_Note"], "checksum")
}

func TestMigrationThatReadsDataHasNoChecksum(t *testing.T) {
	db := openSQLite(t)
	migrator, err := migrations.Migrate(db, migrations.NewMigratorConfig(), M101_Note{column: "text"}, M102_Count_Notes{})
	if !testutils.AssertNilError(t, err, "migrations.Migrate") {
		return
	}
	testutils.AssertEqualWithLabel(t, "", recordedChecksums(t, db)["M102_Count_Notes"], "checksum of a migration that reads data")
	testutils.AssertEqualWithLabel(t, 0, len(migrator.ValidateAppliedMigrations()), "problems")
}

func TestValidateReportsMigrationThatCannotRunAnymore(t *testing.T) {
	db := openSQLite(t)
	_, err := migrations.Migrate(db, migrations.NewMigratorConfig(), M101_Note{column: "text"})
	if !testutils.AssertNilError(t, err, "migrations.Migrate") {
		return
	}
	// same name, now reading data: the dry run fails
	migrator, err := migrations.NewMigrator(db, migrations.NewMigratorConfig())
	if !testutils.AssertNilError(t, err, "migrations.NewMigrator") {
		return
	}
	migrator.Add(M101_Note{column: "text", readData: true})
	problems := migrator.ValidateAppliedMigrations()
	if testutils.AssertEqualWithLabel(t, 1, len(problems), "problems") {
		testutils.AssertErrorMessage(t, `failed to validate migration "M101_Note": invalid query: a migration cannot read data while its checksum is computed`, problems[0], "ValidateAppliedMigrations")
	}
}

func TestOldControlTableGetsChecksumColumn(t *testing.T) {
	db := openSQLite(t)
	_, err := db.SQLExecutor().Exec(`CREATE TABLE "__ormshift_migrations" ("name" TEXT NOT NULL PRIMARY KEY, "applied_at" DATETIME NOT NULL)`)
	if !testutils.AssertNilError(t, err, "create v1 control table") {
		return
	}
	_, _ = db.SQLExecutor().Exec(`INSERT INTO "__ormshift_migrations" ("name", "applied_at") VALUES ('M101_Note', '2026-01-01')`)

	migrator, err := migrations.Migrate(db, migrations.NewMigratorConfig(), M101_Note{column: "text"}, testutils.M001_Create_Table_User{})
	if !testutils.AssertNilError(t, err, "migrations.Migrate") {
		return
	}
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasColumn("__ormshift_migrations", "checksum")), "checksum column")
	checksums := recordedChecksums(t, db)
	testutils.AssertEqualWithLabel(t, "", checksums["M101_Note"], "checksum of a migration applied by v1")
	testutils.AssertEqualWithLabel(t, 64, len(checksums["M001_Create_Table_User"]), "checksum of a new migration")
	testutils.AssertEqualWithLabel(t, 0, len(migrator.ValidateAppliedMigrations()), "problems")
}

func TestWithChecksumColumn(t *testing.T) {
	db := openSQLite(t)
	config := migrations.NewMigratorConfig().WithChecksumColumn("hash")
	testutils.AssertEqualWithLabel(t, "hash", config.ChecksumColumn(), "MigratorConfig.ChecksumColumn")
	_, err := migrations.Migrate(db, config, M101_Note{column: "text"})
	if !testutils.AssertNilError(t, err, "migrations.Migrate") {
		return
	}
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasColumn("__ormshift_migrations", "hash")), "custom checksum column")
}

func TestMigrationFailsWhenTransactionCannotStart(t *testing.T) {
	db := openSQLite(t)
	migrator, err := migrations.NewMigrator(db, migrations.NewMigratorConfig())
	if !testutils.AssertNilError(t, err, "migrations.NewMigrator") {
		return
	}
	migrator.Add(M101_Note{column: "text"})
	if !testutils.AssertNilError(t, migrator.ApplyAllMigrations(), "ApplyAllMigrations") {
		return
	}
	_ = db.Close()
	err = migrator.RevertLastAppliedMigration()
	testutils.AssertErrorMessage(t, "failed to begin migration transaction: sql: database is closed", err, "RevertLastAppliedMigration")
}

package migrations_test

import (
	"strings"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/migrations"
)

func TestMigrate(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	migrator, err := migrations.Migrate(
		db,
		migrations.NewMigratorConfig(),
		testutils.M001_Create_Table_User{},
		testutils.M002_Alter_Table_User_Add_Column_UpdatedAt{},
	)
	if !testutils.AssertNotNilResultAndNilError(t, migrator, err, "migrations.Migrate") {
		return
	}
	userTableName := "user"
	updatedAtColumnName := "updated_at"
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasColumn(userTableName, updatedAtColumnName)), "Migrator.DBSchema.HasColumn[user.updated_at]")
	testutils.AssertEqualWithLabel(t, 2, len(migrator.AppliedMigrations()), "len(Migrator.AppliedMigrations)")
}

func TestMigrateTwice(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	migrator, err := migrations.Migrate(
		db,
		migrations.NewMigratorConfig(),
		testutils.M001_Create_Table_User{},
		testutils.M002_Alter_Table_User_Add_Column_UpdatedAt{},
	)
	if !testutils.AssertNotNilResultAndNilError(t, migrator, err, "migrations.Migrate") {
		return
	}

	migrator, err = migrations.Migrate(
		db,
		migrations.NewMigratorConfig(),
		testutils.M001_Create_Table_User{},
		testutils.M002_Alter_Table_User_Add_Column_UpdatedAt{},
	)
	if !testutils.AssertNotNilResultAndNilError(t, migrator, err, "migrations.Migrate") {
		return
	}

	userTableName := "user"
	updatedAtColumnName := "updated_at"
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasColumn(userTableName, updatedAtColumnName)), "Migrator.DBSchema.HasColumn[user.updated_at]")
	testutils.AssertEqualWithLabel(t, 2, len(migrator.AppliedMigrations()), "len(Migrator.AppliedMigrations)")
}

func TestMigrateFailsWhenDatabaseIsClosed(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	_ = db.Close()

	migrator, err := migrations.Migrate(
		db,
		migrations.NewMigratorConfig(),
		testutils.M001_Create_Table_User{},
		testutils.M002_Alter_Table_User_Add_Column_UpdatedAt{},
	)
	if !testutils.AssertNilResultAndNotNilError(t, migrator, err, "migrations.Migrate") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to migrate: failed to get applied migration names: failed to check table \"__ormshift_migrations\": sql: database is closed", err, "migrations.Migrate")
}

func TestMigrateFailsWhenMigrationUpFails(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	migrator, err := migrations.Migrate(
		db,
		migrations.NewMigratorConfig(),
		testutils.M003_Bad_Migration_Fails_To_Apply{},
	)
	if !testutils.AssertNilResultAndNotNilError(t, migrator, err, "migrations.Migrate") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to apply migration \"M003_Bad_Migration_Fails_To_Apply\": intentionally failed to Up", err, "migrations.Migrate")
}

func TestMigrateWithPointerMigrations(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	migrator, err := migrations.Migrate(
		db,
		migrations.NewMigratorConfig(),
		&testutils.M001_Create_Table_User{},
		&testutils.M002_Alter_Table_User_Add_Column_UpdatedAt{},
		testutils.M001_Create_Table_User{}, // same migration as the pointer above
	)
	if !testutils.AssertNotNilResultAndNilError(t, migrator, err, "migrations.Migrate") {
		return
	}
	testutils.AssertEqualWithLabel(t, 2, len(migrator.Migrations()), "len(Migrator.Migrations)")
	testutils.AssertEqualWithLabel(t, 2, len(migrator.AppliedMigrations()), "len(Migrator.AppliedMigrations)")
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasColumn("user", "updated_at")), "DBSchema.HasColumn[user.updated_at]")

	var names []string
	rows, err := db.DB().Query(`select "name" from "__ormshift_migrations" order by "name"`)
	if !testutils.AssertNilError(t, err, "DB.Query") {
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name string
		_ = rows.Scan(&name)
		names = append(names, name)
	}
	testutils.AssertEqualWithLabel(t, "M001_Create_Table_User,M002_Alter_Table_User_Add_Column_UpdatedAt", strings.Join(names, ","), "recorded migration names")
}

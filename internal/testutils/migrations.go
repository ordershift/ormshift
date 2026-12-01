package testutils

import (
	"fmt"

	"github.com/ordershift/ormshift/v2/migrations"
	"github.com/ordershift/ormshift/v2/schema"
)

// M001 Create_Table_User creates the "user" table.
type M001_Create_Table_User struct{}

func (m M001_Create_Table_User) Up(migrator *migrations.Migrator) error {
	userTable := schema.NewTable("user")
	hasTable, err := migrator.Database().DBSchema().HasTable(userTable.Name())
	if err != nil || hasTable {
		return err
	}

	err = userTable.AddColumns(
		schema.NewColumnParams{
			Name:          "id",
			Type:          schema.Integer,
			AutoIncrement: true,
			NotNull:       true,
		},
		schema.NewColumnParams{
			Name:    "name",
			Type:    schema.Varchar,
			Size:    50,
			NotNull: false,
		},
		schema.NewColumnParams{
			Name:    "email",
			Type:    schema.Varchar,
			Size:    120,
			NotNull: false,
		},
		schema.NewColumnParams{
			Name:    "active",
			Type:    schema.Boolean,
			NotNull: false,
		},
		schema.NewColumnParams{
			Name:    "amount",
			Type:    schema.Monetary,
			NotNull: false,
		},
		schema.NewColumnParams{
			Name:    "percent",
			Type:    schema.Decimal,
			NotNull: false,
		},
		schema.NewColumnParams{
			Name:    "photo",
			Type:    schema.Binary,
			NotNull: false,
		},
	)
	if err != nil {
		return err
	}

	if err = userTable.SetPrimaryKey("id"); err != nil {
		return err
	}

	_, err = migrator.Database().SQLExecutor().Exec(migrator.Database().SQLBuilder().CreateTable(userTable))
	return err
}

func (m M001_Create_Table_User) Down(migrator *migrations.Migrator) error {
	userTableName := "user"
	hasTable, err := migrator.Database().DBSchema().HasTable(userTableName)
	if err != nil || !hasTable {
		return err
	}

	_, err = migrator.Database().SQLExecutor().Exec(migrator.Database().SQLBuilder().DropTable(userTableName))
	return err
}

// M002_Alter_Table_User_Add_Column_UpdatedAt adds the "updated_at" column to the "user" table.
type M002_Alter_Table_User_Add_Column_UpdatedAt struct{}

func (m M002_Alter_Table_User_Add_Column_UpdatedAt) Up(migrator *migrations.Migrator) error {
	userTableName := "user"
	updatedAtColumn := schema.NewColumn(schema.NewColumnParams{
		Name: "updated_at",
		Type: schema.DateTime,
	})
	hasColumn, err := migrator.Database().DBSchema().HasColumn(userTableName, updatedAtColumn.Name())
	if err != nil || hasColumn {
		return err
	}
	_, err = migrator.Database().SQLExecutor().Exec(migrator.Database().SQLBuilder().AlterTableAddColumn(userTableName, updatedAtColumn))
	return err
}

func (m M002_Alter_Table_User_Add_Column_UpdatedAt) Down(migrator *migrations.Migrator) error {
	userTableName := "user"
	updatedAtColumnName := "updated_at"
	hasColumn, err := migrator.Database().DBSchema().HasColumn(userTableName, updatedAtColumnName)
	if err != nil || !hasColumn {
		return err
	}
	_, err = migrator.Database().SQLExecutor().Exec(migrator.Database().SQLBuilder().AlterTableDropColumn(userTableName, updatedAtColumnName))
	return err
}

// M003_Bad_Migration_Fails_To_Apply is a migration that always fails to apply.
type M003_Bad_Migration_Fails_To_Apply struct{}

func (m M003_Bad_Migration_Fails_To_Apply) Up(migrator *migrations.Migrator) error {
	return fmt.Errorf("intentionally failed to Up")
}
func (m M003_Bad_Migration_Fails_To_Apply) Down(migrator *migrations.Migrator) error {
	return nil
}

// M004_Bad_Migration_Fails_To_Revert is a migration that always fails to revert.
type M004_Bad_Migration_Fails_To_Revert struct{}

func (m M004_Bad_Migration_Fails_To_Revert) Up(migrator *migrations.Migrator) error {
	return nil
}
func (m M004_Bad_Migration_Fails_To_Revert) Down(migrator *migrations.Migrator) error {
	return fmt.Errorf("intentionally failed to Down")
}

// M005_Blank_Migration is a migration that does nothing, always succeeding regardless of direction and database state.
type M005_Blank_Migration struct{}

func (m M005_Blank_Migration) Up(migrator *migrations.Migrator) error {
	return nil
}
func (m M005_Blank_Migration) Down(migrator *migrations.Migrator) error {
	return nil
}

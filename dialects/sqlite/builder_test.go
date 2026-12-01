package sqlite_test

import (
	"database/sql"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func TestInteroperateSQLCommandWithNamedArgs(t *testing.T) {
	driver := sqlite.Driver()
	returnedSQL, returnedValue := driver.SQLBuilder().InteroperateSQLCommandWithNamedArgs("select * from table where id = @id", sql.Named("id", 1))
	expectedSQL := "select * from table where id = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, driver.Name()+".InteroperateSQLCommandWithNamedArgs.SQL")
	testutils.AssertEqualWithLabel(t, "id", returnedValue[0].(sql.NamedArg).Name, driver.Name()+".InteroperateSQLCommandWithNamedArgs.Name")
	testutils.AssertEqualWithLabel(t, 1, returnedValue[0].(sql.NamedArg).Value.(int), driver.Name()+".InteroperateSQLCommandWithNamedArgs.Value")
}

func TestCreateTable(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	userTable := testutils.FakeUserTable(t)
	expectedSQL := "CREATE TABLE \"user\" (\"id\" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,\"email\" TEXT NOT NULL,\"name\" TEXT NOT NULL," +
		"\"password_hash\" TEXT,\"active\" INTEGER,\"created_at\" DATETIME,\"updated_at\" DATETIME,\"user_master\" INTEGER," +
		"\"master_user_id\" INTEGER,\"licence_price\" REAL,\"relevance\" REAL,\"photo\" BLOB,\"any\" TEXT,CONSTRAINT \"UC_user_email\" UNIQUE (\"email\"));"
	returnedSQL := sqlBuilder.CreateTable(userTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	productAttributeTable := testutils.FakeProductAttributeTable(t)
	expectedSQL = "CREATE TABLE \"product_attribute\" (\"product_id\" INTEGER NOT NULL,\"attribute_id\" INTEGER NOT NULL,\"value\" TEXT," +
		"\"position\" INTEGER,CONSTRAINT \"PK_product_attribute\" PRIMARY KEY (\"product_id\",\"attribute_id\"),CONSTRAINT \"FK_product_attribute_product\" FOREIGN KEY (\"product_id\") REFERENCES \"product\" (\"id\"),CONSTRAINT \"FK_product_attribute_attribute\" FOREIGN KEY (\"attribute_id\") REFERENCES \"attribute\" (\"id\"));"
	returnedSQL = sqlBuilder.CreateTable(productAttributeTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	// Single-column PK that is not integer autoincrement uses table-level CONSTRAINT (not inline).
	tbl := schema.NewTable("config")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "key", Type: schema.Varchar, Size: 50, NotNull: true})
	_ = tbl.SetPrimaryKey("key")
	expectedSQL = "CREATE TABLE \"config\" (\"key\" TEXT NOT NULL,CONSTRAINT \"PK_config\" PRIMARY KEY (\"key\"));"
	returnedSQL = sqlBuilder.CreateTable(tbl)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable single non-integer PK")

	tableWithCompositeFKAndUC := testutils.FakeTableWithCompositeFKAndUC(t)
	expectedSQL = "CREATE TABLE \"booking\" (\"resource_id\" INTEGER NOT NULL,\"slot_date\" TEXT NOT NULL,\"slot_hour\" INTEGER NOT NULL,\"guest_id\" INTEGER,CONSTRAINT \"PK_booking\" PRIMARY KEY (\"resource_id\",\"slot_date\",\"slot_hour\"),CONSTRAINT \"FK_booking_resource_schedule\" FOREIGN KEY (\"resource_id\",\"slot_date\") REFERENCES \"resource_schedule\" (\"resource_id\",\"schedule_date\"),CONSTRAINT \"UC_booking_resource_id_slot_date_slot_hour\" UNIQUE (\"resource_id\",\"slot_date\",\"slot_hour\"));"
	returnedSQL = sqlBuilder.CreateTable(tableWithCompositeFKAndUC)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable with composite FK and UC")
}

func TestCreateTableWithAutoIncrementOutsideSingleColumnPK(t *testing.T) {
	newTable := func(t *testing.T, pk ...string) schema.Table {
		t.Helper()
		tbl := schema.NewTable("user")
		err := tbl.AddColumns(
			schema.NewColumnParams{Name: "id", Type: schema.Integer, NotNull: true, AutoIncrement: true},
			schema.NewColumnParams{Name: "email", Type: schema.Varchar, Size: 80, NotNull: true},
		)
		if !testutils.AssertNilError(t, err, "Table.AddColumns") {
			t.FailNow()
		}
		if len(pk) > 0 {
			_ = tbl.SetPrimaryKey(pk...)
		}
		return tbl
	}
	tests := []struct {
		name     string
		table    schema.Table
		expected string
	}{
		{
			name:     "composite primary key with the auto-increment column (issue #23)",
			table:    newTable(t, "id", "email"),
			expected: "CREATE TABLE \"user\" (\"id\" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,\"email\" TEXT NOT NULL);",
		},
		{
			name:     "no primary key",
			table:    newTable(t),
			expected: "CREATE TABLE \"user\" (\"id\" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,\"email\" TEXT NOT NULL);",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			returnedSQL := sqlite.Driver().SQLBuilder().CreateTable(tt.table)
			testutils.AssertEqualWithLabel(t, tt.expected, returnedSQL, "SQLBuilder.CreateTable")

			db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
			if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
				return
			}
			defer func() { _ = db.Close() }()
			_, err = db.SQLExecutor().Exec(returnedSQL)
			if !testutils.AssertNilError(t, err, "DB.Exec(CreateTable)") {
				return
			}
			q, args := db.SQLBuilder().InsertWithValues("user", ormshift.ColumnsValues{"email": "a@b.c"})
			_, err = db.SQLExecutor().Exec(q, args...)
			if !testutils.AssertNilError(t, err, "DB.Exec(Insert)") {
				return
			}
			var id int64
			err = db.DB().QueryRow(`select "id" from "user"`).Scan(&id)
			if testutils.AssertNilError(t, err, "QueryRow") {
				testutils.AssertEqualWithLabel(t, int64(1), id, "generated id")
			}
		})
	}
}

func TestDropTable(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	expectedSQL := "DROP TABLE \"user\";"
	returnedSQL := sqlBuilder.DropTable(userTableName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DropTable")
}

func TestAlterTableAddColumn(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	updatedAtColumn := testutils.FakeUpdatedAtColumn(t)
	expectedSQL := "ALTER TABLE \"user\" ADD COLUMN \"updated_at\" DATETIME;"
	returnedSQL := sqlBuilder.AlterTableAddColumn(userTableName, updatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	createdAtColumn := testutils.FakeCreatedAtColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"created_at\" DATETIME NOT NULL DEFAULT '1900-01-01 00:00:00.000000 +00:00';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, createdAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	activatedAtColumn := testutils.FakeActivatedAtColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"activated_at\" DATETIME NOT NULL DEFAULT '1900-01-01 00:00:00.000000';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, activatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	priceColumn := testutils.FakePriceColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"price\" REAL NOT NULL DEFAULT 0.0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, priceColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	scoreColumn := testutils.FakeScoreColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"score\" INTEGER NOT NULL DEFAULT 0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, scoreColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	nameColumn := testutils.FakeNameColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"name\" TEXT NOT NULL DEFAULT '';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, nameColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	columnWithDefault := schema.NewColumn(schema.NewColumnParams{Name: "quantity", Type: schema.Integer, Default: "0"})
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"quantity\" INTEGER DEFAULT 0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, columnWithDefault)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn with Default")

	columnWithCheck := schema.NewColumn(schema.NewColumnParams{Name: "score", Type: schema.Integer, Check: "score >= 0 AND score <= 100"})
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"score\" INTEGER CHECK (score >= 0 AND score <= 100);"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, columnWithCheck)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn with Check")
}

func TestAlterTableDropColumn(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	updatedAtColumnName := testutils.FakeUpdatedAtColumnName(t)
	expectedSQL := "ALTER TABLE \"user\" DROP COLUMN \"updated_at\";"
	returnedSQL := sqlBuilder.AlterTableDropColumn(userTableName, updatedAtColumnName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableDropColumn")
}

func TestInsert(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Insert("product", []string{"id", "sku", "name", "description"})
	expectedSQL := "insert into \"product\" (\"id\",\"sku\",\"name\",\"description\") values (@id,@sku,@name,@description)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Insert")
}

func TestInsertWithValues(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.InsertWithValues("product", ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.9", "name": "Trufa Sabor Amarula 30g Cacaushow"})
	expectedSQL := "insert into \"product\" (\"id\",\"name\",\"sku\") values (@id,@name,@sku)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.InsertWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.InsertWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.InsertWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "name", Value: "Trufa Sabor Amarula 30g Cacaushow"}, "SQLBuilder.InsertWithValues.Values[1]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[2], sql.NamedArg{Name: "sku", Value: "1.005.12.9"}, "SQLBuilder.InsertWithValues.Values[2]")
}

func TestUpdate(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Update("product", []string{"sku", "name", "description"}, []string{"id"})
	expectedSQL := "update \"product\" set \"sku\" = @sku,\"name\" = @name,\"description\" = @description where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Update")
}

func TestUpdateWithValues(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.UpdateWithValues("product", []string{"sku", "name"}, []string{"id"}, ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.5", "name": "Trufa Sabor Amarula 18g Cacaushow"})
	expectedSQL := "update \"product\" set \"sku\" = @sku,\"name\" = @name where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.UpdateWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.UpdateWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.UpdateWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "name", Value: "Trufa Sabor Amarula 18g Cacaushow"}, "SQLBuilder.UpdateWithValues.Values[1]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[2], sql.NamedArg{Name: "sku", Value: "1.005.12.5"}, "SQLBuilder.UpdateWithValues.Values[2]")
}

func TestDelete(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Delete("product", []string{"id"})
	expectedSQL := "delete from \"product\" where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Delete")
}

func TestDeleteWithValues(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.DeleteWithValues("product", ormshift.ColumnsValues{"id": 1})
	expectedSQL := "delete from \"product\" where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DeleteWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 1, len(returnedValues), "SQLBuilder.DeleteWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.DeleteWithValues.Values[0]")
}

func TestSelect(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Select("product", []string{"id", "name", "description"}, []string{"sku", "active"})
	expectedSQL := "select \"id\",\"name\",\"description\" from \"product\" where \"sku\" = @sku and \"active\" = @active"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Select")
}

func TestSelectWithValues(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.SelectWithValues("product", []string{"id", "sku", "name", "description"}, ormshift.ColumnsValues{"category_id": 1, "active": true})
	expectedSQL := "select \"id\",\"sku\",\"name\",\"description\" from \"product\" where \"active\" = @active and \"category_id\" = @category_id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.SelectWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 2, len(returnedValues), "SQLBuilder.SelectWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "active", Value: true}, "SQLBuilder.SelectWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "category_id", Value: 1}, "SQLBuilder.SelectWithValues.Values[1]")
}

func TestSelectWithPagination(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.SelectWithPagination("select * from product", 10, 5)
	expectedSQL := "select * from product LIMIT 10 OFFSET 40"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.SelectWithPagination")
}

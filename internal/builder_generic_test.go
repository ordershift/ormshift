package internal_test

import (
	"database/sql"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/internal"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func TestCreateTable(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	userTable := testutils.FakeUserTable(t)
	expectedSQL := "CREATE TABLE \"user\" (\"id\" <<TYPE_1>>,\"email\" <<TYPE_2>>,\"name\" <<TYPE_2>>,\"password_hash\" <<TYPE_2>>," +
		"\"active\" <<TYPE_6>>,\"created_at\" <<TYPE_4>>,\"updated_at\" <<TYPE_8>>,\"user_master\" <<TYPE_1>>,\"master_user_id\" <<TYPE_1>>," +
		"\"licence_price\" <<TYPE_3>>,\"relevance\" <<TYPE_5>>,\"photo\" <<TYPE_7>>,\"any\" <<TYPE_-1>>, CONSTRAINT \"PK_user\" PRIMARY KEY (\"id\"), CONSTRAINT \"UC_user_email\" UNIQUE (\"email\"));"
	returnedSQL := sqlBuilder.CreateTable(userTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	productAttributeTable := testutils.FakeProductAttributeTable(t)
	expectedSQL = "CREATE TABLE \"product_attribute\" (\"product_id\" <<TYPE_1>>,\"attribute_id\" <<TYPE_1>>,\"value\" <<TYPE_2>>,\"position\" <<TYPE_1>>, CONSTRAINT \"PK_product_attribute\" PRIMARY KEY (\"product_id\",\"attribute_id\"), CONSTRAINT \"FK_product_attribute_product\" FOREIGN KEY (\"product_id\") REFERENCES \"product\" (\"id\"), CONSTRAINT \"FK_product_attribute_attribute\" FOREIGN KEY (\"attribute_id\") REFERENCES \"attribute\" (\"id\"));"
	returnedSQL = sqlBuilder.CreateTable(productAttributeTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	tableWithCompositeFKAndUC := testutils.FakeTableWithCompositeFKAndUC(t)
	expectedSQL = "CREATE TABLE \"booking\" (\"resource_id\" <<TYPE_1>>,\"slot_date\" <<TYPE_2>>,\"slot_hour\" <<TYPE_1>>,\"guest_id\" <<TYPE_1>>, CONSTRAINT \"PK_booking\" PRIMARY KEY (\"resource_id\",\"slot_date\",\"slot_hour\"), CONSTRAINT \"FK_booking_resource_schedule\" FOREIGN KEY (\"resource_id\",\"slot_date\") REFERENCES \"resource_schedule\" (\"resource_id\",\"schedule_date\"), CONSTRAINT \"UC_booking_resource_id_slot_date_slot_hour\" UNIQUE (\"resource_id\",\"slot_date\",\"slot_hour\"));"
	returnedSQL = sqlBuilder.CreateTable(tableWithCompositeFKAndUC)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable with composite FK and UC")

	tableWithDefault := schema.NewTable("config")
	_ = tableWithDefault.AddColumns(schema.NewColumnParams{Name: "key", Type: schema.Varchar, Size: 50, Default: "'default'"})
	_ = tableWithDefault.SetPrimaryKey("key")
	expectedSQL = "CREATE TABLE \"config\" (\"key\" <<TYPE_2>> DEFAULT 'default', CONSTRAINT \"PK_config\" PRIMARY KEY (\"key\"));"
	returnedSQL = sqlBuilder.CreateTable(tableWithDefault)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable with column Default")

	tableWithCheck := schema.NewTable("product")
	_ = tableWithCheck.AddColumns(schema.NewColumnParams{Name: "price", Type: schema.Monetary, Check: "price >= 0"})
	_ = tableWithCheck.SetPrimaryKey("price")
	expectedSQL = "CREATE TABLE \"product\" (\"price\" <<TYPE_3>> CHECK (price >= 0), CONSTRAINT \"PK_product\" PRIMARY KEY (\"price\"));"
	returnedSQL = sqlBuilder.CreateTable(tableWithCheck)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable with column Check")
}

func TestDropTable(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	userTableName := testutils.FakeUserTableName(t)
	expectedSQL := "DROP TABLE \"user\";"
	returnedSQL := sqlBuilder.DropTable(userTableName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DropTable")
}

func TestAlterTableAddColumn(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	userTableName := testutils.FakeUserTableName(t)

	updatedAtColumn := testutils.FakeUpdatedAtColumn(t)
	expectedSQL := "ALTER TABLE \"user\" ADD COLUMN \"updated_at\" <<TYPE_4>>;"
	returnedSQL := sqlBuilder.AlterTableAddColumn(userTableName, updatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	createdAtColumn := testutils.FakeCreatedAtColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"created_at\" <<TYPE_8>> DEFAULT '1900-01-01 00:00:00.000000 +00:00';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, createdAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	activatedAtColumn := testutils.FakeActivatedAtColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"activated_at\" <<TYPE_4>> DEFAULT '1900-01-01 00:00:00.000000';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, activatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	priceColumn := testutils.FakePriceColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"price\" <<TYPE_3>> DEFAULT 0.0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, priceColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	scoreColumn := testutils.FakeScoreColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"score\" <<TYPE_1>> DEFAULT 0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, scoreColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	nameColumn := testutils.FakeNameColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"name\" <<TYPE_2>> DEFAULT '';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, nameColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	columnWithDefault := schema.NewColumn(schema.NewColumnParams{Name: "quantity", Type: schema.Integer, Default: "42"})
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"quantity\" <<TYPE_1>> DEFAULT 42;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, columnWithDefault)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn with Default")
}

func TestAlterTableDropColumn(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	userTableName := testutils.FakeUserTableName(t)
	updatedAtColumnName := testutils.FakeUpdatedAtColumnName(t)
	expectedSQL := "ALTER TABLE \"user\" DROP COLUMN \"updated_at\";"
	returnedSQL := sqlBuilder.AlterTableDropColumn(userTableName, updatedAtColumnName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableDropColumn")
}

func TestInsert(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL := sqlBuilder.Insert("product", []string{"id", "sku", "name", "description"})
	expectedSQL := "insert into \"product\" (\"id\",\"sku\",\"name\",\"description\") values (@id,@sku,@name,@description)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Insert")
}

func TestInsertWithValues(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL, returnedValues := sqlBuilder.InsertWithValues("product", ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.9", "name": "Trufa Sabor Amarula 30g Cacaushow"})
	expectedSQL := "insert into \"product\" (\"id\",\"name\",\"sku\") values (@id,@name,@sku)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.InsertWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.InsertWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.InsertWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "name", Value: "Trufa Sabor Amarula 30g Cacaushow"}, "SQLBuilder.InsertWithValues.Values[1]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[2], sql.NamedArg{Name: "sku", Value: "1.005.12.9"}, "SQLBuilder.InsertWithValues.Values[2]")
}

func TestUpdate(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL := sqlBuilder.Update("product", []string{"sku", "name", "description"}, []string{"id"})
	expectedSQL := "update \"product\" set \"sku\" = @sku,\"name\" = @name,\"description\" = @description where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Update")
}

func TestUpdateWithValues(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL, returnedValues := sqlBuilder.UpdateWithValues("product", []string{"sku", "name"}, []string{"id"}, ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.5", "name": "Trufa Sabor Amarula 18g Cacaushow"})
	expectedSQL := "update \"product\" set \"sku\" = @sku,\"name\" = @name where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.UpdateWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.UpdateWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.UpdateWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "name", Value: "Trufa Sabor Amarula 18g Cacaushow"}, "SQLBuilder.UpdateWithValues.Values[1]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[2], sql.NamedArg{Name: "sku", Value: "1.005.12.5"}, "SQLBuilder.UpdateWithValues.Values[2]")
}

func TestDelete(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL := sqlBuilder.Delete("product", []string{"id"})
	expectedSQL := "delete from \"product\" where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Delete")
}

func TestDeleteWithValues(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL, returnedValues := sqlBuilder.DeleteWithValues("product", ormshift.ColumnsValues{"id": 1})
	expectedSQL := "delete from \"product\" where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DeleteWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 1, len(returnedValues), "SQLBuilder.DeleteWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.DeleteWithValues.Values[0]")
}

func TestSelect(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL := sqlBuilder.Select("product", []string{"id", "name", "description"}, []string{"sku", "active"})
	expectedSQL := "select \"id\",\"name\",\"description\" from \"product\" where \"sku\" = @sku and \"active\" = @active"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Select")
}

func TestSelectWithValues(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL, returnedValues := sqlBuilder.SelectWithValues("product", []string{"id", "sku", "name", "description"}, ormshift.ColumnsValues{"category_id": 1, "active": true})
	expectedSQL := "select \"id\",\"sku\",\"name\",\"description\" from \"product\" where \"active\" = @active and \"category_id\" = @category_id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.SelectWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 2, len(returnedValues), "SQLBuilder.SelectWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "active", Value: true}, "SQLBuilder.SelectWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "category_id", Value: 1}, "SQLBuilder.SelectWithValues.Values[1]")
}

func TestSelectWithPagination(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)

	returnedSQL := sqlBuilder.SelectWithPagination("select * from product", 10, 5)
	expectedSQL := "select * from product LIMIT 10 OFFSET 40"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.SelectWithPagination")
}

func TestInteroperateSQLCommandWithNamedArgs(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, testutils.FakeInteroperateSQLCommandWithNamedArgsFunc)
	returnedSQL, returnedNamedArgs := sqlBuilder.InteroperateSQLCommandWithNamedArgs("original command", sql.NamedArg{Name: "param1", Value: 1})
	expectedSQL := "command has been modified"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.InteroperateSQLCommandWithNamedArgs.SQL")
	testutils.AssertEqualWithLabel(t, 1, len(returnedNamedArgs), "SQLBuilder.InteroperateSQLCommandWithNamedArgs.NamedArgs")
	testutils.AssertNamedArgEqualWithLabel(t, returnedNamedArgs[0], sql.NamedArg{Name: "param1", Value: 1}, "SQLBuilder.InteroperateSQLCommandWithNamedArgs.NamedArgs[0]")
}

func TestColumnDefinition(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(testutils.FakeColumnDefinitionFunc, nil, nil)
	column := schema.NewColumn(schema.NewColumnParams{Name: "column_name", Type: schema.Integer, Size: 0})
	table := "test_table"
	returnedSQL := sqlBuilder.AlterTableAddColumn(table, column)
	testutils.AssertEqualWithLabel(t, "ALTER TABLE \"test_table\" ADD COLUMN fake;", returnedSQL, "SQLBuilder.ColumnDefinition")
}

func TestQuoteIdentifier(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, testutils.FakeQuoteIdentifierFunc, nil)
	column := schema.NewColumn(schema.NewColumnParams{Name: "column_name", Type: schema.Integer, Size: 0})
	table := "test_table"
	returnedSQL := sqlBuilder.AlterTableAddColumn(table, column)
	testutils.AssertEqualWithLabel(t, "ALTER TABLE quoted_test_table ADD COLUMN quoted_column_name <<TYPE_1>>;", returnedSQL, "SQLBuilder.QuoteIdentifier")
}

func TestAddColumnDefault(t *testing.T) {
	tests := []struct {
		name     string
		params   schema.NewColumnParams
		expected string
	}{
		{"nullable column needs no default", schema.NewColumnParams{Name: "c", Type: schema.Integer}, ""},
		{"user default is already in the definition", schema.NewColumnParams{Name: "c", Type: schema.Integer, NotNull: true, Default: "7"}, ""},
		{"integer", schema.NewColumnParams{Name: "c", Type: schema.Integer, NotNull: true}, " DEFAULT 0"},
		{"boolean", schema.NewColumnParams{Name: "c", Type: schema.Boolean, NotNull: true}, " DEFAULT 0"},
		{"decimal", schema.NewColumnParams{Name: "c", Type: schema.Decimal, NotNull: true}, " DEFAULT 0.0"},
		{"monetary", schema.NewColumnParams{Name: "c", Type: schema.Monetary, NotNull: true}, " DEFAULT 0.0"},
		{"datetime", schema.NewColumnParams{Name: "c", Type: schema.DateTime, NotNull: true}, " DEFAULT '1900-01-01 00:00:00.000000'"},
		{"datetimeoffset", schema.NewColumnParams{Name: "c", Type: schema.DateTimeOffSet, NotNull: true}, " DEFAULT '1900-01-01 00:00:00.000000 +00:00'"},
		{"date", schema.NewColumnParams{Name: "c", Type: schema.Date, NotNull: true}, " DEFAULT '1900-01-01'"},
		{"varchar", schema.NewColumnParams{Name: "c", Type: schema.Varchar, NotNull: true}, " DEFAULT ''"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutils.AssertEqualWithLabel(t, tt.expected, internal.AddColumnDefault(schema.NewColumn(tt.params)), "internal.AddColumnDefault")
		})
	}
}

func TestGenericCreateIndexAndDropIndex(t *testing.T) {
	sqlBuilder := internal.NewGenericSQLBuilder(nil, nil, nil)
	tbl := schema.NewTable("t")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "a", Type: schema.Integer})
	_ = tbl.AddUniqueIndex("a")
	testutils.AssertEqualWithLabel(t, `CREATE UNIQUE INDEX IF NOT EXISTS "UX_t_a" ON "t" ("a");`, sqlBuilder.CreateIndex("t", tbl.Indexes()[0]), "SQLBuilder.CreateIndex")
	testutils.AssertEqualWithLabel(t, `DROP INDEX IF EXISTS "UX_t_a";`, sqlBuilder.DropIndex("t", "UX_t_a"), "SQLBuilder.DropIndex")
}

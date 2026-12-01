package sqlserver_test

import (
	"database/sql"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlserver"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func TestInteroperateSQLCommandWithNamedArgs(t *testing.T) {
	driver := sqlserver.Driver()
	returnedSQL, returnedValue := driver.SQLBuilder().InteroperateSQLCommandWithNamedArgs("select * from table where id = @id", sql.Named("id", 1))
	expectedSQL := "select * from table where id = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, driver.Name()+".InteroperateSQLCommandWithNamedArgs.SQL")
	testutils.AssertEqualWithLabel(t, "id", returnedValue[0].(sql.NamedArg).Name, driver.Name()+".InteroperateSQLCommandWithNamedArgs.Name")
	testutils.AssertEqualWithLabel(t, 1, returnedValue[0].(sql.NamedArg).Value.(int), driver.Name()+".InteroperateSQLCommandWithNamedArgs.Value")
}

func TestCreateTable(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	userTable := testutils.FakeUserTable(t)
	expectedSQL := "CREATE TABLE [user] ([id] BIGINT NOT NULL IDENTITY (1, 1),[email] VARCHAR(80) NOT NULL,[name] VARCHAR(50) NOT NULL," +
		"[password_hash] VARCHAR(256),[active] BIT,[created_at] DATETIME2(6),[updated_at] DATETIMEOFFSET(6),[user_master] BIGINT,[master_user_id] BIGINT," +
		"[licence_price] MONEY,[relevance] FLOAT,[photo] VARBINARY(MAX),[any] VARCHAR, CONSTRAINT [PK_user] PRIMARY KEY ([id]), CONSTRAINT [UC_user_email] UNIQUE ([email]));"
	returnedSQL := sqlBuilder.CreateTable(userTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	productAttributeTable := testutils.FakeProductAttributeTable(t)
	expectedSQL = "CREATE TABLE [product_attribute] ([product_id] BIGINT NOT NULL,[attribute_id] BIGINT NOT NULL,[value] VARCHAR(75),[position] BIGINT, CONSTRAINT [PK_product_attribute] PRIMARY KEY ([product_id],[attribute_id]), CONSTRAINT [FK_product_attribute_product] FOREIGN KEY ([product_id]) REFERENCES [product] ([id]), CONSTRAINT [FK_product_attribute_attribute] FOREIGN KEY ([attribute_id]) REFERENCES [attribute] ([id]));"
	returnedSQL = sqlBuilder.CreateTable(productAttributeTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	tableWithCompositeFKAndUC := testutils.FakeTableWithCompositeFKAndUC(t)
	expectedSQL = "CREATE TABLE [booking] ([resource_id] BIGINT NOT NULL,[slot_date] VARCHAR(10) NOT NULL,[slot_hour] BIGINT NOT NULL,[guest_id] BIGINT, CONSTRAINT [PK_booking] PRIMARY KEY ([resource_id],[slot_date],[slot_hour]), CONSTRAINT [FK_booking_resource_schedule] FOREIGN KEY ([resource_id],[slot_date]) REFERENCES [resource_schedule] ([resource_id],[schedule_date]), CONSTRAINT [UC_booking_resource_id_slot_date_slot_hour] UNIQUE ([resource_id],[slot_date],[slot_hour]));"
	returnedSQL = sqlBuilder.CreateTable(tableWithCompositeFKAndUC)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable with composite FK and UC")
}

func TestDropTable(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	expectedSQL := "DROP TABLE [user];"
	returnedSQL := sqlBuilder.DropTable(userTableName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DropTable")
}

func TestAlterTableAddColumn(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	updatedAtColumn := testutils.FakeUpdatedAtColumn(t)
	expectedSQL := "ALTER TABLE [user] ADD [updated_at] DATETIME2(6);"
	returnedSQL := sqlBuilder.AlterTableAddColumn(userTableName, updatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	createdAtColumn := testutils.FakeCreatedAtColumn(t)
	expectedSQL = "ALTER TABLE [user] ADD [created_at] DATETIMEOFFSET(6) NOT NULL DEFAULT '1900-01-01 00:00:00.000000 +00:00';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, createdAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	activatedAtColumn := testutils.FakeActivatedAtColumn(t)
	expectedSQL = "ALTER TABLE [user] ADD [activated_at] DATETIME2(6) NOT NULL DEFAULT '1900-01-01 00:00:00.000000';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, activatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	priceColumn := testutils.FakePriceColumn(t)
	expectedSQL = "ALTER TABLE [user] ADD [price] MONEY NOT NULL DEFAULT 0.0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, priceColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	scoreColumn := testutils.FakeScoreColumn(t)
	expectedSQL = "ALTER TABLE [user] ADD [score] BIGINT NOT NULL DEFAULT 0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, scoreColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	nameColumn := testutils.FakeNameColumn(t)
	expectedSQL = "ALTER TABLE [user] ADD [name] VARCHAR(50) NOT NULL DEFAULT '';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, nameColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	columnNotNullOnly := schema.NewColumn(schema.NewColumnParams{Name: "code", Type: schema.Varchar, Size: 20, NotNull: true})
	expectedSQL = "ALTER TABLE [user] ADD [code] VARCHAR(20) NOT NULL DEFAULT '';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, columnNotNullOnly)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn with NotNull")

	columnWithCheck := schema.NewColumn(schema.NewColumnParams{Name: "score", Type: schema.Integer, Check: "score >= 0 AND score <= 100"})
	expectedSQL = "ALTER TABLE [user] ADD [score] BIGINT CHECK (score >= 0 AND score <= 100);"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, columnWithCheck)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn with Check")
}

func TestAlterTableDropColumn(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	updatedAtColumnName := testutils.FakeUpdatedAtColumnName(t)
	expectedSQL := "DECLARE @df sysname = (SELECT d.name FROM sys.default_constraints d JOIN sys.columns c ON c.object_id = d.parent_object_id AND c.column_id = d.parent_column_id WHERE d.parent_object_id = OBJECT_ID(N'[user]') AND c.name = N'updated_at'); IF @df IS NOT NULL EXEC(N'ALTER TABLE [user] DROP CONSTRAINT [' + @df + N']'); ALTER TABLE [user] DROP COLUMN [updated_at];"
	returnedSQL := sqlBuilder.AlterTableDropColumn(userTableName, updatedAtColumnName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableDropColumn")
}

func TestInsert(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Insert("product", []string{"id", "sku", "name", "description"})
	expectedSQL := "insert into [product] ([id],[sku],[name],[description]) values (@id,@sku,@name,@description)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Insert")
}

func TestInsertWithValues(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.InsertWithValues("product", ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.9", "name": "Trufa Sabor Amarula 30g Cacaushow"})
	expectedSQL := "insert into [product] ([id],[name],[sku]) values (@id,@name,@sku)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.InsertWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.InsertWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.InsertWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "name", Value: "Trufa Sabor Amarula 30g Cacaushow"}, "SQLBuilder.InsertWithValues.Values[1]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[2], sql.NamedArg{Name: "sku", Value: "1.005.12.9"}, "SQLBuilder.InsertWithValues.Values[2]")
}

func TestUpdate(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Update("product", []string{"sku", "name", "description"}, []string{"id"})
	expectedSQL := "update [product] set [sku] = @sku,[name] = @name,[description] = @description where [id] = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Update")
}

func TestUpdateWithValues(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.UpdateWithValues("product", []string{"sku", "name"}, []string{"id"}, ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.5", "name": "Trufa Sabor Amarula 18g Cacaushow"})
	expectedSQL := "update [product] set [sku] = @sku,[name] = @name where [id] = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.UpdateWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.UpdateWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.UpdateWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "name", Value: "Trufa Sabor Amarula 18g Cacaushow"}, "SQLBuilder.UpdateWithValues.Values[1]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[2], sql.NamedArg{Name: "sku", Value: "1.005.12.5"}, "SQLBuilder.UpdateWithValues.Values[2]")
}

func TestDelete(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Delete("product", []string{"id"})
	expectedSQL := "delete from [product] where [id] = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Delete")
}

func TestDeleteWithValues(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.DeleteWithValues("product", ormshift.ColumnsValues{"id": 1})
	expectedSQL := "delete from [product] where [id] = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DeleteWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 1, len(returnedValues), "SQLBuilder.DeleteWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "id", Value: 1}, "SQLBuilder.DeleteWithValues.Values[0]")
}

func TestSelect(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Select("product", []string{"id", "name", "description"}, []string{"sku", "active"})
	expectedSQL := "select [id],[name],[description] from [product] where [sku] = @sku and [active] = @active"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Select")
}

func TestSelectWithValues(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.SelectWithValues("product", []string{"id", "sku", "name", "description"}, ormshift.ColumnsValues{"category_id": 1, "active": true})
	expectedSQL := "select [id],[sku],[name],[description] from [product] where [active] = @active and [category_id] = @category_id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.SelectWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 2, len(returnedValues), "SQLBuilder.SelectWithValues.Values")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[0], sql.NamedArg{Name: "active", Value: true}, "SQLBuilder.SelectWithValues.Values[0]")
	testutils.AssertNamedArgEqualWithLabel(t, returnedValues[1], sql.NamedArg{Name: "category_id", Value: 1}, "SQLBuilder.SelectWithValues.Values[1]")
}

func TestSelectWithPagination(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	tests := []struct {
		name     string
		sql      string
		size     uint
		number   uint
		expected string
	}{
		{"adds an order by when there is none", "select * from product", 10, 5, "select * from product ORDER BY (SELECT NULL) OFFSET 40 ROWS FETCH NEXT 10 ROWS ONLY"},
		{"keeps the caller order by", "select * from product Order  By [id]", 10, 1, "select * from product Order  By [id] OFFSET 0 ROWS FETCH NEXT 10 ROWS ONLY"},
		{"does not take a column name as order by", "select [border_by] from product", 10, 2, "select [border_by] from product ORDER BY (SELECT NULL) OFFSET 10 ROWS FETCH NEXT 10 ROWS ONLY"},
		{"without size returns the sql unchanged", "select * from product", 0, 3, "select * from product"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			returnedSQL := sqlBuilder.SelectWithPagination(tt.sql, tt.size, tt.number)
			testutils.AssertEqualWithLabel(t, tt.expected, returnedSQL, "SQLBuilder.SelectWithPagination")
		})
	}
}

func TestVarcharWithoutSizeIsMax(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	tbl := schema.NewTable("note")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "text", Type: schema.Varchar})
	testutils.AssertEqualWithLabel(t, "CREATE TABLE [note] ([text] VARCHAR(MAX));", sqlBuilder.CreateTable(tbl), "SQLBuilder.CreateTable")

	column := schema.NewColumn(schema.NewColumnParams{Name: "text", Type: schema.Varchar, NotNull: true})
	testutils.AssertEqualWithLabel(t, "ALTER TABLE [note] ADD [text] VARCHAR(MAX) NOT NULL DEFAULT '';", sqlBuilder.AlterTableAddColumn("note", column), "SQLBuilder.AlterTableAddColumn")
}

func TestAlterTableAddColumnWithAddColumnInTableName(t *testing.T) {
	sqlBuilder := sqlserver.Driver().SQLBuilder()

	column := schema.NewColumn(schema.NewColumnParams{Name: "c", Type: schema.Integer})
	expectedSQL := "ALTER TABLE [t ADD COLUMN x] ADD [c] BIGINT;"
	testutils.AssertEqualWithLabel(t, expectedSQL, sqlBuilder.AlterTableAddColumn("t ADD COLUMN x", column), "SQLBuilder.AlterTableAddColumn")
}

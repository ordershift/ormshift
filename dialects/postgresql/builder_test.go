package postgresql_test

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/postgresql"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func TestInteroperateSQLCommandWithNamedArgs(t *testing.T) {
	driver := postgresql.Driver()
	returnedSQL, returnedValue := driver.SQLBuilder().InteroperateSQLCommandWithNamedArgs(
		"select * from user where role = @role and active = @active and master = @master",
		sql.Named("role", "admin"),
		sql.Named("active", true),
		sql.Named("master", false),
	)
	expectedSQL := "select * from user where role = $1 and active = $2 and master = $3"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.SQL")
	testutils.AssertEqualWithLabel(t, "admin", returnedValue[0].(string), "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.Value.1")
	testutils.AssertEqualWithLabel(t, 1, returnedValue[1].(int), "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.Value.2")
	testutils.AssertEqualWithLabel(t, 0, returnedValue[2].(int), "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.Value.3")
	returnedSQL, returnedValue = driver.SQLBuilder().InteroperateSQLCommandWithNamedArgs(
		"update user set role = @role where role = @role",
		sql.Named("role", "admin"),
	)
	expectedSQL = "update user set role = $1 where role = $1"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.SQL")
	testutils.AssertEqualWithLabel(t, "admin", returnedValue[0].(string), "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.Value.1")
	returnedSQL, returnedValue = driver.SQLBuilder().InteroperateSQLCommandWithNamedArgs(
		"delete from user where id = @id",
		sql.Named("role", "admin"),
	)
	expectedSQL = "delete from user where id = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.SQL")
	testutils.AssertEqualWithLabel(t, "admin", returnedValue[0].(string), "DriverPostgresql.InteroperateSQLCommandWithNamedArgs.Value.1")
}

type failingValuer struct{}

func (failingValuer) Value() (driver.Value, error) { return nil, errors.New("boom") }

// decimalValuer has a value-receiver Value, like decimal.Decimal: calling it on a nil pointer panics.
type decimalValuer struct{ text string }

func (d decimalValuer) Value() (driver.Value, error) { return d.text, nil }

// flagValuer has a value-receiver Value that returns a bool.
type flagValuer struct{ on bool }

func (f flagValuer) Value() (driver.Value, error) { return f.on, nil }

// pointerValuer has a pointer-receiver Value that handles nil, so it is still called.
type pointerValuer struct{}

func (p *pointerValuer) Value() (driver.Value, error) {
	if p == nil {
		return true, nil
	}
	return false, nil
}

func TestInteroperateSQLCommandWithNamedArgsConvertsBooleans(t *testing.T) {
	builder := postgresql.Driver().SQLBuilder()
	yes, no := true, false
	var nilBool *bool
	var nilDecimal *decimalValuer
	var nilFlag *flagValuer
	var nilPointerValuer *pointerValuer
	decimal := &decimalValuer{text: "1.5"}
	tests := []struct {
		name     string
		value    any
		expected any
	}{
		{"bool true", true, 1},
		{"bool false", false, 0},
		{"*bool true", &yes, 1},
		{"*bool false", &no, 0},
		{"nil *bool stays NULL", nilBool, nil},
		{"valid sql.NullBool", sql.NullBool{Bool: true, Valid: true}, 1},
		{"invalid sql.NullBool is kept", sql.NullBool{}, sql.NullBool{}},
		{"valuer of another type is kept", sql.NullString{String: "x", Valid: true}, sql.NullString{String: "x", Valid: true}},
		{"nil pointer to a value-receiver valuer is NULL", nilDecimal, nil},
		{"nil pointer to a value-receiver bool valuer is NULL", nilFlag, nil},
		{"pointer to a value-receiver valuer is kept", decimal, decimal},
		{"pointer to a value-receiver bool valuer is converted", &flagValuer{on: true}, 1},
		{"value-receiver valuer is kept", decimalValuer{text: "2"}, decimalValuer{text: "2"}},
		{"nil pointer-receiver valuer is still called", nilPointerValuer, 1},
		{"nil is kept", nil, nil},
		{"int is kept", 42, 42},
		{"other values are kept", "x", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, values := builder.InteroperateSQLCommandWithNamedArgs("select @v", sql.Named("v", tt.value))
			if values[0] != tt.expected {
				t.Errorf("value = %#v, want %#v", values[0], tt.expected)
			}
		})
	}

	_, values := builder.InteroperateSQLCommandWithNamedArgs("select @v", sql.Named("v", failingValuer{}))
	if _, ok := values[0].(failingValuer); !ok {
		t.Errorf("a valuer that fails must be kept for the driver to report the error, got %#v", values[0])
	}
}

func TestVarcharWithoutSizeHasNoLimit(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	tbl := schema.NewTable("note")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "text", Type: schema.Varchar, NotNull: true})
	testutils.AssertEqualWithLabel(t, "CREATE TABLE \"note\" (\"text\" VARCHAR NOT NULL);", sqlBuilder.CreateTable(tbl), "SQLBuilder.CreateTable")
}

func TestCreateTable(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	userTable := testutils.FakeUserTable(t)
	expectedSQL := "CREATE TABLE \"user\" (\"id\" BIGSERIAL NOT NULL,\"email\" VARCHAR(80) NOT NULL,\"name\" VARCHAR(50) NOT NULL," +
		"\"password_hash\" VARCHAR(256),\"active\" SMALLINT,\"created_at\" TIMESTAMP(6),\"updated_at\" TIMESTAMPTZ(6),\"user_master\" BIGINT,\"master_user_id\" BIGINT," +
		"\"licence_price\" NUMERIC(17,2),\"relevance\" DOUBLE PRECISION,\"photo\" BYTEA,\"any\" VARCHAR, CONSTRAINT \"PK_user\" PRIMARY KEY (\"id\"), CONSTRAINT \"UC_user_email\" UNIQUE (\"email\"));"
	returnedSQL := sqlBuilder.CreateTable(userTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	productAttributeTable := testutils.FakeProductAttributeTable(t)
	expectedSQL = "CREATE TABLE \"product_attribute\" (\"product_id\" BIGINT NOT NULL,\"attribute_id\" BIGINT NOT NULL,\"value\" VARCHAR(75),\"position\" BIGINT, CONSTRAINT \"PK_product_attribute\" PRIMARY KEY (\"product_id\",\"attribute_id\"), CONSTRAINT \"FK_product_attribute_product\" FOREIGN KEY (\"product_id\") REFERENCES \"product\" (\"id\"), CONSTRAINT \"FK_product_attribute_attribute\" FOREIGN KEY (\"attribute_id\") REFERENCES \"attribute\" (\"id\"));"
	returnedSQL = sqlBuilder.CreateTable(productAttributeTable)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable")

	tableWithCompositeFKAndUC := testutils.FakeTableWithCompositeFKAndUC(t)
	expectedSQL = "CREATE TABLE \"booking\" (\"resource_id\" BIGINT NOT NULL,\"slot_date\" VARCHAR(10) NOT NULL,\"slot_hour\" BIGINT NOT NULL,\"guest_id\" BIGINT, CONSTRAINT \"PK_booking\" PRIMARY KEY (\"resource_id\",\"slot_date\",\"slot_hour\"), CONSTRAINT \"FK_booking_resource_schedule\" FOREIGN KEY (\"resource_id\",\"slot_date\") REFERENCES \"resource_schedule\" (\"resource_id\",\"schedule_date\"), CONSTRAINT \"UC_booking_resource_id_slot_date_slot_hour\" UNIQUE (\"resource_id\",\"slot_date\",\"slot_hour\"));"
	returnedSQL = sqlBuilder.CreateTable(tableWithCompositeFKAndUC)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.CreateTable with composite FK and UC")
}

func TestDropTable(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	expectedSQL := "DROP TABLE \"user\";"
	returnedSQL := sqlBuilder.DropTable(userTableName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DropTable")
}

func TestAlterTableAddColumn(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	updatedAtColumn := testutils.FakeUpdatedAtColumn(t)
	expectedSQL := "ALTER TABLE \"user\" ADD COLUMN \"updated_at\" TIMESTAMP(6);"
	returnedSQL := sqlBuilder.AlterTableAddColumn(userTableName, updatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	createdAtColumn := testutils.FakeCreatedAtColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"created_at\" TIMESTAMPTZ(6) NOT NULL DEFAULT '1900-01-01 00:00:00.000000 +00:00';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, createdAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	activatedAtColumn := testutils.FakeActivatedAtColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"activated_at\" TIMESTAMP(6) NOT NULL DEFAULT '1900-01-01 00:00:00.000000';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, activatedAtColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	priceColumn := testutils.FakePriceColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"price\" NUMERIC(17,2) NOT NULL DEFAULT 0.0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, priceColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	scoreColumn := testutils.FakeScoreColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"score\" BIGINT NOT NULL DEFAULT 0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, scoreColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	nameColumn := testutils.FakeNameColumn(t)
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"name\" VARCHAR(50) NOT NULL DEFAULT '';"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, nameColumn)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn")

	columnWithDefault := schema.NewColumn(schema.NewColumnParams{Name: "quantity", Type: schema.Integer, Default: "0"})
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"quantity\" BIGINT DEFAULT 0;"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, columnWithDefault)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn with Default")

	columnWithCheck := schema.NewColumn(schema.NewColumnParams{Name: "score", Type: schema.Integer, Check: "score >= 0 AND score <= 100"})
	expectedSQL = "ALTER TABLE \"user\" ADD COLUMN \"score\" BIGINT CHECK (score >= 0 AND score <= 100);"
	returnedSQL = sqlBuilder.AlterTableAddColumn(userTableName, columnWithCheck)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableAddColumn with Check")
}

func TestAlterTableDropColumn(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	userTableName := testutils.FakeUserTableName(t)
	updatedAtColumnName := testutils.FakeUpdatedAtColumnName(t)
	expectedSQL := "ALTER TABLE \"user\" DROP COLUMN \"updated_at\";"
	returnedSQL := sqlBuilder.AlterTableDropColumn(userTableName, updatedAtColumnName)
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.AlterTableDropColumn")
}

func TestInsert(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Insert("product", []string{"id", "sku", "name", "description"})
	expectedSQL := "insert into \"product\" (\"id\",\"sku\",\"name\",\"description\") values (@id,@sku,@name,@description)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Insert")
}

func TestInsertWithValues(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.InsertWithValues("product", ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.9", "name": "Trufa Sabor Amarula 30g Cacaushow"})
	expectedSQL := "insert into \"product\" (\"id\",\"name\",\"sku\") values ($1,$2,$3)"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.InsertWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.InsertWithValues.Values")
	testutils.AssertEqualWithLabel(t, 1, returnedValues[0], "SQLBuilder.InsertWithValues.Values[0]")
	testutils.AssertEqualWithLabel(t, "Trufa Sabor Amarula 30g Cacaushow", returnedValues[1], "SQLBuilder.InsertWithValues.Values[1]")
	testutils.AssertEqualWithLabel(t, "1.005.12.9", returnedValues[2], "SQLBuilder.InsertWithValues.Values[2]")
}

func TestUpdate(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Update("product", []string{"sku", "name", "description"}, []string{"id"})
	expectedSQL := "update \"product\" set \"sku\" = @sku,\"name\" = @name,\"description\" = @description where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Update")
}

func TestUpdateWithValues(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.UpdateWithValues("product", []string{"sku", "name"}, []string{"id"}, ormshift.ColumnsValues{"id": 1, "sku": "1.005.12.5", "name": "Trufa Sabor Amarula 18g Cacaushow"})
	expectedSQL := "update \"product\" set \"sku\" = $3,\"name\" = $2 where \"id\" = $1"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.UpdateWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 3, len(returnedValues), "SQLBuilder.UpdateWithValues.Values")
	testutils.AssertEqualWithLabel(t, 1, returnedValues[0], "SQLBuilder.UpdateWithValues.Values[0]")
	testutils.AssertEqualWithLabel(t, "Trufa Sabor Amarula 18g Cacaushow", returnedValues[1], "SQLBuilder.UpdateWithValues.Values[1]")
	testutils.AssertEqualWithLabel(t, "1.005.12.5", returnedValues[2], "SQLBuilder.UpdateWithValues.Values[2]")
}

func TestDelete(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Delete("product", []string{"id"})
	expectedSQL := "delete from \"product\" where \"id\" = @id"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Delete")
}

func TestDeleteWithValues(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.DeleteWithValues("product", ormshift.ColumnsValues{"id": 1})
	expectedSQL := "delete from \"product\" where \"id\" = $1"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.DeleteWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 1, len(returnedValues), "SQLBuilder.DeleteWithValues.Values")
	testutils.AssertEqualWithLabel(t, 1, returnedValues[0], "SQLBuilder.DeleteWithValues.Values[0]")
}

func TestSelect(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.Select("product", []string{"id", "name", "description"}, []string{"sku", "active"})
	expectedSQL := "select \"id\",\"name\",\"description\" from \"product\" where \"sku\" = @sku and \"active\" = @active"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.Select")
}

func TestSelectWithValues(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL, returnedValues := sqlBuilder.SelectWithValues("product", []string{"id", "sku", "name", "description"}, ormshift.ColumnsValues{"category_id": 1, "active": true})
	expectedSQL := "select \"id\",\"sku\",\"name\",\"description\" from \"product\" where \"active\" = $1 and \"category_id\" = $2"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.SelectWithValues.SQL")
	testutils.AssertEqualWithLabel(t, 2, len(returnedValues), "SQLBuilder.SelectWithValues.Values")
	testutils.AssertEqualWithLabel(t, 1, returnedValues[0], "SQLBuilder.SelectWithValues.Values[0]")
	testutils.AssertEqualWithLabel(t, 1, returnedValues[1], "SQLBuilder.SelectWithValues.Values[1]")
}

func TestSelectWithPagination(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()

	returnedSQL := sqlBuilder.SelectWithPagination("select * from product", 10, 5)
	expectedSQL := "select * from product LIMIT 10 OFFSET 40"
	testutils.AssertEqualWithLabel(t, expectedSQL, returnedSQL, "SQLBuilder.SelectWithPagination")
}

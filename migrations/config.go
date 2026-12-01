package migrations

type MigratorConfig struct {
	table          string
	nameCol        string
	nameMaxLen     uint
	appliedAtCol   string
	checksumCol    string
	noTransactions bool
}

func NewMigratorConfig() *MigratorConfig {
	config := MigratorConfig{
		table:        "__ormshift_migrations",
		nameCol:      "name",
		nameMaxLen:   250,
		appliedAtCol: "applied_at",
		checksumCol:  "checksum",
	}
	return &config
}

func (mc *MigratorConfig) WithTableName(table string) *MigratorConfig {
	mc.table = table
	return mc
}
func (mc *MigratorConfig) WithColumnNames(nameCol, appliedAtCol string) *MigratorConfig {
	mc.nameCol = nameCol
	mc.appliedAtCol = appliedAtCol
	return mc
}
func (mc *MigratorConfig) WithMigrationNameMaxLength(maxLength uint) *MigratorConfig {
	mc.nameMaxLen = maxLength
	return mc
}

// WithChecksumColumn changes the name of the column that keeps the checksum of each applied migration.
func (mc *MigratorConfig) WithChecksumColumn(checksumCol string) *MigratorConfig {
	mc.checksumCol = checksumCol
	return mc
}

// WithoutTransactions runs each migration directly on the database instead of inside a
// transaction, for statements that cannot run in one (e.g. CREATE INDEX CONCURRENTLY in
// PostgreSQL). A migration that fails halfway then leaves its partial changes.
func (mc *MigratorConfig) WithoutTransactions() *MigratorConfig {
	mc.noTransactions = true
	return mc
}

func (mc *MigratorConfig) TableName() string {
	return mc.table
}
func (mc *MigratorConfig) MigrationNameColumn() string {
	return mc.nameCol
}
func (mc *MigratorConfig) MigrationNameMaxLength() uint {
	return mc.nameMaxLen
}
func (mc *MigratorConfig) AppliedAtColumn() string {
	return mc.appliedAtCol
}
func (mc *MigratorConfig) ChecksumColumn() string {
	return mc.checksumCol
}

// UsesTransactions reports whether each migration runs inside its own transaction (the default).
func (mc *MigratorConfig) UsesTransactions() bool {
	return !mc.noTransactions
}

package schema

import (
	"database/sql"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/ordershift/ormshift/v2/errs"
)

// Querier runs queries: *sql.DB and *sql.Tx implement it.
type Querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

type DBSchema struct {
	db                   Querier
	empty                bool // NewEmptyDBSchema: nothing exists
	tableNamesQuery      string
	columnTypesQueryFunc ColumnTypesQueryFunc
}

type ColumnTypesQueryFunc func(table string) string

func NewDBSchema(
	db Querier,
	tableNamesQuery string,
	columnTypesQueryFunc ColumnTypesQueryFunc,
) (*DBSchema, error) {
	if db == nil || isNilPointer(db) {
		err := errs.Nil("db")
		return nil, failedToGetDBSchema(err)
	}
	return &DBSchema{
		db:                   db,
		tableNamesQuery:      tableNamesQuery,
		columnTypesQueryFunc: columnTypesQueryFunc,
	}, nil
}

func isNilPointer(value any) bool {
	v := reflect.ValueOf(value)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// NewEmptyDBSchema returns a schema in which no table nor column exists, without a database.
// The migrator uses it to compute checksums the same way whatever the state of the database.
func NewEmptyDBSchema() *DBSchema {
	return &DBSchema{empty: true}
}

// WithQuerier returns a copy of the schema that runs its queries with q, e.g. inside a transaction.
func (s *DBSchema) WithQuerier(q Querier) *DBSchema {
	copied := *s
	copied.db = q
	return &copied
}

func failedToGetDBSchema(err error) error {
	return errs.FailedTo("get db schema", err)
}

// HasTable reports whether the database has the table, comparing names case-insensitively.
// It returns an error when the database cannot be queried, so that a connection failure is
// not mistaken for a missing table.
func (s *DBSchema) HasTable(table string) (bool, error) {
	if s.empty {
		return false, nil
	}
	tables, err := s.fetchTableNames()
	if err != nil {
		return false, errs.FailedTo(fmt.Sprintf("check table %q", table), err)
	}
	return slices.ContainsFunc(tables, func(t string) bool {
		return strings.EqualFold(t, table)
	}), nil
}

func (s *DBSchema) fetchTableNames() (tableNames []string, err error) {
	rows, err := s.db.Query(s.tableNamesQuery)
	if err != nil {
		return
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	table := ""
	for rows.Next() {
		err = rows.Scan(&table)
		if err != nil {
			return
		}
		tableNames = append(tableNames, table)
	}
	err = rows.Err()
	return
}

// HasColumn reports whether the table has the column, comparing names case-insensitively.
// A missing table has no columns (false, nil); a failure to query the database is an error.
func (s *DBSchema) HasColumn(table, column string) (bool, error) {
	hasTable, err := s.HasTable(table)
	if err != nil || !hasTable {
		return false, err
	}
	columnTypes, err := s.fetchColumnTypes(table)
	if err != nil {
		return false, errs.FailedTo(fmt.Sprintf("check column %q in table %q", column, table), err)
	}
	return slices.ContainsFunc(columnTypes, func(ct *sql.ColumnType) bool {
		return strings.EqualFold(ct.Name(), column)
	}), nil
}

func (s *DBSchema) fetchColumnTypes(table string) (columnTypes []*sql.ColumnType, err error) {
	rows, err := s.db.Query(s.columnTypesQueryFunc(table))
	if err != nil {
		return
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	columnTypes, err = rows.ColumnTypes()
	return
}

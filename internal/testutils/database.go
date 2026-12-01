package testutils

import (
	"database/sql"
	"fmt"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/schema"
)

// FakeDriver always returns the underlying driver behavior.
type FakeDriver struct {
	underlyingDriver ormshift.DatabaseDriver
}

func NewFakeDriver(underlyingDriver ormshift.DatabaseDriver) ormshift.DatabaseDriver {
	return &FakeDriver{
		underlyingDriver: underlyingDriver,
	}
}
func (d *FakeDriver) ConnectionString(params ormshift.ConnectionParams) string {
	return d.underlyingDriver.ConnectionString(params)
}
func (d *FakeDriver) Name() string {
	return d.underlyingDriver.Name()
}
func (d *FakeDriver) SQLBuilder() ormshift.SQLBuilder {
	return d.underlyingDriver.SQLBuilder()
}
func (d *FakeDriver) DBSchema(db *sql.DB) (*schema.DBSchema, error) {
	return d.underlyingDriver.DBSchema(db)
}

// FakeDriverInvalidConnectionString always returns an empty connection string.
type FakeDriverInvalidConnectionString struct {
	underlyingDriver ormshift.DatabaseDriver
}

func NewFakeDriverInvalidConnectionString(underlyingDriver ormshift.DatabaseDriver) ormshift.DatabaseDriver {
	return &FakeDriverInvalidConnectionString{
		underlyingDriver: underlyingDriver,
	}
}
func (d *FakeDriverInvalidConnectionString) ConnectionString(params ormshift.ConnectionParams) string {
	return "invalid-connection-string"
}
func (d *FakeDriverInvalidConnectionString) Name() string {
	return d.underlyingDriver.Name()
}
func (d *FakeDriverInvalidConnectionString) SQLBuilder() ormshift.SQLBuilder {
	return d.underlyingDriver.SQLBuilder()
}
func (d *FakeDriverInvalidConnectionString) DBSchema(db *sql.DB) (*schema.DBSchema, error) {
	return d.underlyingDriver.DBSchema(db)
}

// FakeDriverBadSchema always returns an error when attempting to get the DB schema.
type FakeDriverBadSchema struct {
	underlyingDriver ormshift.DatabaseDriver
}

func NewFakeDriverBadSchema(underlyingDriver ormshift.DatabaseDriver) ormshift.DatabaseDriver {
	return &FakeDriverBadSchema{
		underlyingDriver: underlyingDriver,
	}
}
func (d *FakeDriverBadSchema) ConnectionString(params ormshift.ConnectionParams) string {
	return d.underlyingDriver.ConnectionString(params)
}
func (d *FakeDriverBadSchema) Name() string {
	return d.underlyingDriver.Name()
}
func (d *FakeDriverBadSchema) SQLBuilder() ormshift.SQLBuilder {
	return d.underlyingDriver.SQLBuilder()
}
func (d *FakeDriverBadSchema) DBSchema(db *sql.DB) (*schema.DBSchema, error) {
	return nil, fmt.Errorf("intentionally bad schema")
}

// FakeDriverBadName always returns an invalid name.
type FakeDriverBadName struct {
	underlyingDriver ormshift.DatabaseDriver
}

func NewFakeDriverBadName(underlyingDriver ormshift.DatabaseDriver) ormshift.DatabaseDriver {
	return &FakeDriverBadName{
		underlyingDriver: underlyingDriver,
	}
}
func (d *FakeDriverBadName) ConnectionString(params ormshift.ConnectionParams) string {
	return d.underlyingDriver.ConnectionString(params)
}
func (d *FakeDriverBadName) Name() string {
	return "bad-driver-name"
}
func (d *FakeDriverBadName) SQLBuilder() ormshift.SQLBuilder {
	return d.underlyingDriver.SQLBuilder()
}
func (d *FakeDriverBadName) DBSchema(db *sql.DB) (*schema.DBSchema, error) {
	return d.underlyingDriver.DBSchema(db)
}

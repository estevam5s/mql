package driver

import (
	"database/sql/driver"
	"fmt"
)

type MQLDriver struct{}

func (d *MQLDriver) Open(name string) (driver.Conn, error) {
	return &MQLConn{dsn: name}, nil
}

type MQLConn struct {
	dsn string
}

func (c *MQLConn) Prepare(query string) (driver.Stmt, error) {
	return nil, fmt.Errorf("not implemented")
}

func (c *MQLConn) Begin() (driver.Tx, error) {
	return nil, fmt.Errorf("not implemented")
}

func (c *MQLConn) Close() error {
	return nil
}

type MQLTx struct{}

func (t *MQLTx) Commit() error {
	return fmt.Errorf("not implemented")
}

func (t *MQLTx) Rollback() error {
	return fmt.Errorf("not implemented")
}

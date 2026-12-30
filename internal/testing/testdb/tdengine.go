package testdb

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pressly/dockermanage"
	_ "github.com/taosdata/driver-go/v3/taosWS"
)

const (
	// https://hub.docker.com/r/tdengine/tdengine
	TDENGINE_IMAGE   = "tdengine/tdengine"
	TDENGINE_VERSION = "3.3.8.4"
	TDENGINE_PORT    = 6041

	TDENGINE_DB       = "goose_test"
	TDENGINE_USER     = "root"
	TDENGINE_PASSWORD = "taosdata"
)

// NewTDengine starts a TDengine docker container. Returns db connection and a docker cleanup function.
func NewTDengine(options ...OptionsFunc) (db *sql.DB, cleanup func(), err error) {
	return newTDengine(options...)
}

func newTDengine(opts ...OptionsFunc) (*sql.DB, func(), error) {
	option := applyOptions(opts)
	var db *sql.DB
	ready := func(ctx context.Context, container *dockermanage.Container) error {
		addr, err := container.Addr(TDENGINE_PORT)
		if err != nil {
			return err
		}
		adminDSN := fmt.Sprintf("%s:%s@ws(%s)/", TDENGINE_USER, TDENGINE_PASSWORD, addr)
		admin, err := openAndPing(ctx, "taosWS", adminDSN)
		if err != nil {
			return err
		}
		defer admin.Close()
		if _, err := admin.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS "+TDENGINE_DB); err != nil {
			return err
		}
		dsn := fmt.Sprintf("%s:%s@ws(%s)/%s", TDENGINE_USER, TDENGINE_PASSWORD, addr, TDENGINE_DB)
		candidate, err := openAndPing(ctx, "taosWS", dsn)
		if err != nil {
			return err
		}
		db = candidate
		return nil
	}
	_, cleanup, err := startContainer(option, TDENGINE_IMAGE+":"+TDENGINE_VERSION, readyTimeout, ready,
		portOption(option, TDENGINE_PORT),
	)
	if err != nil {
		return nil, nil, err
	}
	return db, cleanup, nil
}

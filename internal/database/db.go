package database

import (
	"fmt"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	*gorm.DB
	sqlDB interface{Close() error}
}

func (d *DB) Close() error{
	if d == nil || d.sqlDB == nil{
		return nil
	}
	return d.sqlDB.Close()
}

func ConnectSQLite(dbPath string) (*DB, error){
	gormDB, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil{
		return nil, fmt.Errorf("Open sqlite failed: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return  nil,  fmt.Errorf("get sql.DB failed: %w", err)
	}

	// Maximum number of open connections to the database
	sqlDB.SetMaxOpenConns(100)
	
	// Maximum number of idle connections retained in the pool.
	sqlDB.SetMaxIdleConns(10)
	
	// Maximum amount of time a connection may be reused.
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Maximum amount of time a connection may sit idle before being closed.
	sqlDB.SetConnMaxIdleTime(1 * time.Minute)
	
	return &DB{DB: gormDB, sqlDB: sqlDB}, nil
}
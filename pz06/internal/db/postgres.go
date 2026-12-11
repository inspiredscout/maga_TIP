package db

import (
	"context"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"time"
)

func Connect(dsn string) (*gorm.DB, error) {
	d, e := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true, Logger: logger.Default.LogMode(logger.Silent), NamingStrategy: schema.NamingStrategy{TablePrefix: "pz06_"}})
	if e != nil {
		return nil, e
	}
	s, e := d.DB()
	if e != nil {
		return nil, e
	}
	s.SetMaxOpenConns(10)
	s.SetMaxIdleConns(5)
	s.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if e = s.PingContext(ctx); e != nil {
		s.Close()
		return nil, e
	}
	return d, nil
}

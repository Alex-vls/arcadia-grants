package database

import (
	"fmt"
	"time"

	"arcadia-grants/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB represents the database connection
type DB struct {
	*gorm.DB
}

// Create wraps gorm Create method
func (db *DB) Create(value interface{}) *gorm.DB {
	return db.DB.Create(value)
}

// First wraps gorm First method
func (db *DB) First(dest interface{}, conds ...interface{}) *gorm.DB {
	return db.DB.First(dest, conds...)
}

// Where wraps gorm Where method
func (db *DB) Where(query interface{}, args ...interface{}) *gorm.DB {
	return db.DB.Where(query, args...)
}

// Model wraps gorm Model method
func (db *DB) Model(value interface{}) *gorm.DB {
	return db.DB.Model(value)
}

// Preload wraps gorm Preload method
func (db *DB) Preload(query string, args ...interface{}) *gorm.DB {
	return db.DB.Preload(query, args...)
}

// Save wraps gorm Save method
func (db *DB) Save(value interface{}) *gorm.DB {
	return db.DB.Save(value)
}

// Delete wraps gorm Delete method
func (db *DB) Delete(value interface{}, conds ...interface{}) *gorm.DB {
	return db.DB.Delete(value, conds...)
}

// Updates wraps gorm Updates method
func (db *DB) Updates(values interface{}) *gorm.DB {
	return db.DB.Updates(values)
}

// Count wraps gorm Count method
func (db *DB) Count(count *int64) *gorm.DB {
	return db.DB.Count(count)
}

// Offset wraps gorm Offset method
func (db *DB) Offset(offset int) *gorm.DB {
	return db.DB.Offset(offset)
}

// Limit wraps gorm Limit method
func (db *DB) Limit(limit int) *gorm.DB {
	return db.DB.Limit(limit)
}

// Order wraps gorm Order method
func (db *DB) Order(value interface{}) *gorm.DB {
	return db.DB.Order(value)
}

// Find wraps gorm Find method
func (db *DB) Find(dest interface{}, conds ...interface{}) *gorm.DB {
	return db.DB.Find(dest, conds...)
}

// Update wraps gorm Update method
func (db *DB) Update(column string, value interface{}) *gorm.DB {
	return db.DB.Update(column, value)
}

// Select wraps gorm Select method
func (db *DB) Select(query interface{}, args ...interface{}) *gorm.DB {
	return db.DB.Select(query, args...)
}

// Scan wraps gorm Scan method
func (db *DB) Scan(dest interface{}) *gorm.DB {
	return db.DB.Scan(dest)
}

// Connect establishes a connection to the database
func Connect(cfg config.DatabaseConfig) (*DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxOpenConns(cfg.MaxConnections)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{DB: db}, nil
}

// RunMigrations runs database migrations
func RunMigrations(cfg config.DatabaseConfig) error {
	db, err := Connect(cfg)
	if err != nil {
		return err
	}

	// Auto migrate models
	if err := db.AutoMigrate(
		&Grant{},
		&Vote{},
		&VotingSession{},
		&Distribution{},
		&CharityProject{},
		&Donation{},
		&User{},
	); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// Close closes the database connection
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

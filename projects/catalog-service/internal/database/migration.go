package model

import (
	"context"

	"gorm.io/gorm"
)

// MigrateUp applies all pending migrations.
func MigrateUp(db *gorm.DB) error {
	return db.AutoMigrate(
		&Category{},
		&Product{},
		&Tag{},
	)
}

// MigrateDown rolls back the last migration.
func MigrateDown(db *gorm.DB) error {
	return db.Migrator().DropTable("products", "tags", "categories", "product_categories", "product_tags")
}

// HasTable checks if a table exists.
func HasTable(db *gorm.DB, tableName string) bool {
	return db.Migrator().HasTable(tableName)
}

// CreateIndex creates an index if it doesn't exist.
func CreateIndex(db *gorm.DB, indexName string, tableName string, columnNames ...string) error {
	if db.Migrator().HasIndex(tableName, indexName) {
		return nil
	}
	return db.Migrator().CreateIndex(&gorm.DB{}, tableName, indexName, columnNames...)
}

// DropIndex drops an index if it exists.
func DropIndex(db *gorm.DB, indexName string, tableName string) error {
	if !db.Migrator().HasIndex(tableName, indexName) {
		return nil
	}
	return db.Migrator().DropIndex(tableName, indexName)
}

// CreateCategoryTable creates the categories table.
func CreateCategoryTable(db *gorm.DB) error {
	if db.Migrator().HasTable(&Category{}) {
		return nil
	}
	return db.Migrator().CreateTable(&Category{})
}

// CreateProductTable creates the products table.
func CreateProductTable(db *gorm.DB) error {
	if db.Migrator().HasTable(&Product{}) {
		return nil
	}
	return db.Migrator().CreateTable(&Product{})
}

// CreateTagTable creates the tags table.
func CreateTagTable(db *gorm.DB) error {
	if db.Migrator().HasTable(&Tag{}) {
		return nil
	}
	return db.Migrator().CreateTable(&Tag{})
}

// CreateProductCategoriesTable creates the product_categories join table.
func CreateProductCategoriesTable(db *gorm.DB) error {
	return db.Migrator().CreateTable(&Product{})
}

// CreateProductTagsTable creates the product_tags join table.
func CreateProductTagsTable(db *gorm.DB) error {
	return db.Migrator().CreateTable(&Product{})
}

// EnsureDBConnection checks if the database connection is healthy.
func EnsureDBConnection(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

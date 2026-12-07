// app/database/database.go

package database

import (
	"iam-box/app/entities"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&entities.Permission{}, &entities.Decision{}); err != nil {
		return err
	}

	return db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_permissions_unique
		ON permissions (user_id, action, resource_type, COALESCE(resource_id, ''))
	`).Error
}

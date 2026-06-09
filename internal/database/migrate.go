package database

import "gorm.io/gorm"

func AutoMigrate(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	if err := db.AutoMigrate(RegisteredModels()...); err != nil {
		return err
	}

	return ApplyTableComments(db)
}

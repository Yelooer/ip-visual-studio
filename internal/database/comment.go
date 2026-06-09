package database

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type tableCommenter interface {
	TableName() string
	TableComment() string
}

func ApplyTableComments(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	for _, model := range RegisteredModels() {
		commenter, ok := model.(tableCommenter)
		if !ok {
			continue
		}
		comment := commenter.TableComment()
		if comment == "" {
			continue
		}
		escapedComment := strings.ReplaceAll(comment, "'", "''")
		sql := fmt.Sprintf("ALTER TABLE `%s` COMMENT = '%s'", commenter.TableName(), escapedComment)
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("apply comment for %s: %w", commenter.TableName(), err)
		}
	}

	return nil
}

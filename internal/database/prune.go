package database

import (
	"fmt"
	"sort"
	"strings"

	"gorm.io/gorm"
)

type PruneReport struct {
	KeptTables    []string
	DroppedTables []string
}

func ActiveBusinessTables() []string {
	tables := make([]string, 0, len(RegisteredModels()))
	for _, model := range RegisteredModels() {
		if named, ok := model.(interface{ TableName() string }); ok {
			tables = append(tables, named.TableName())
		}
	}
	sort.Strings(tables)
	return tables
}

func PruneUnusedTables(db *gorm.DB) (*PruneReport, error) {
	report, err := PruneUnusedTablesPlan(db)
	if err != nil {
		return nil, err
	}
	for _, table := range report.DroppedTables {
		if err := dropTable(db, table); err != nil {
			return nil, err
		}
	}
	return report, nil
}

func PruneUnusedTablesPlan(db *gorm.DB) (*PruneReport, error) {
	if db == nil {
		return &PruneReport{}, nil
	}

	keep := make(map[string]struct{})
	for _, table := range ActiveBusinessTables() {
		keep[table] = struct{}{}
	}

	tables, err := currentTables(db)
	if err != nil {
		return nil, err
	}

	report := &PruneReport{KeptTables: ActiveBusinessTables()}
	for _, table := range tables {
		if _, ok := keep[table]; ok {
			continue
		}
		report.DroppedTables = append(report.DroppedTables, table)
	}

	sort.Strings(report.DroppedTables)
	return report, nil
}

func currentTables(db *gorm.DB) ([]string, error) {
	var tables []string
	rows, err := db.Raw("SHOW FULL TABLES WHERE Table_type = 'BASE TABLE'").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var tableName string
		var tableType string
		if err := rows.Scan(&tableName, &tableType); err != nil {
			return nil, err
		}
		tables = append(tables, tableName)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(tables)
	return tables, nil
}

func dropTable(db *gorm.DB, table string) error {
	table = strings.TrimSpace(table)
	if table == "" {
		return nil
	}
	escaped := strings.ReplaceAll(table, "`", "``")
	if err := db.Exec("SET FOREIGN_KEY_CHECKS = 0").Error; err != nil {
		return err
	}
	if err := db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS `%s`", escaped)).Error; err != nil {
		_ = db.Exec("SET FOREIGN_KEY_CHECKS = 1").Error
		return err
	}
	return db.Exec("SET FOREIGN_KEY_CHECKS = 1").Error
}

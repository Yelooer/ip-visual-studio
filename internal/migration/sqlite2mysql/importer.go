package sqlite2mysql

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"gorm.io/gorm"
)

func ImportDump(db *gorm.DB, dump *Dump) error {
	if db == nil {
		return fmt.Errorf("mysql db is nil")
	}
	if dump == nil {
		return fmt.Errorf("dump is nil")
	}
	if err := validateDumpTables(dump); err != nil {
		return err
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SET FOREIGN_KEY_CHECKS = 0").Error; err != nil {
			return err
		}
		defer func() {
			_ = tx.Exec("SET FOREIGN_KEY_CHECKS = 1").Error
		}()

		for _, plan := range DefaultPlans() {
			rows := dump.Tables[plan.Name]
			if len(rows) == 0 {
				continue
			}

			for _, row := range rows {
				normalized := normalizeRow(plan, row)
				if err := tx.Table(plan.Name).Create(normalized).Error; err != nil {
					return fmt.Errorf("insert into %s: %w", plan.Name, err)
				}
			}
		}

		if err := tx.Exec("SET FOREIGN_KEY_CHECKS = 1").Error; err != nil {
			return err
		}
		return nil
	})
}

func validateDumpTables(dump *Dump) error {
	knownTables := make(map[string]struct{}, len(DefaultPlans()))
	for _, item := range DefaultPlans() {
		knownTables[item.Name] = struct{}{}
	}

	var unknown []string
	for tableName := range dump.Tables {
		if _, ok := knownTables[tableName]; ok {
			continue
		}
		unknown = append(unknown, tableName)
	}

	if len(unknown) == 0 {
		return nil
	}

	slices.Sort(unknown)
	return fmt.Errorf("dump contains tables without import plans: %s", strings.Join(unknown, ", "))
}

func ImportDumpFile(db *gorm.DB, path string) error {
	dump, err := LoadDump(path)
	if err != nil {
		return err
	}
	return ImportDump(db, dump)
}

func normalizeRow(plan TablePlan, row map[string]interface{}) map[string]interface{} {
	normalized := make(map[string]interface{}, len(row))
	jsonColumns := make(map[string]struct{}, len(plan.JSONColumns))
	timeColumns := make(map[string]struct{}, len(plan.TimeColumns))

	for _, name := range plan.JSONColumns {
		jsonColumns[name] = struct{}{}
	}
	for _, name := range plan.TimeColumns {
		timeColumns[name] = struct{}{}
	}

	for key, value := range row {
		switch typed := value.(type) {
		case string:
			switch {
			case key == plan.PrimaryKey || strings.HasSuffix(key, "_id"):
				normalized[key] = NormalizeUUID(typed)
			case hasKey(jsonColumns, key):
				normalized[key] = NormalizeJSON(typed, "{}")
			case hasKey(timeColumns, key):
				if strings.TrimSpace(typed) == "" {
					normalized[key] = nil
				} else {
					normalized[key] = typed
				}
			default:
				normalized[key] = typed
			}
		default:
			if hasKey(jsonColumns, key) {
				raw, err := json.Marshal(typed)
				if err != nil {
					normalized[key] = "{}"
				} else {
					normalized[key] = string(raw)
				}
				continue
			}
			normalized[key] = typed
		}
	}

	return normalized
}

func hasKey(values map[string]struct{}, key string) bool {
	_, ok := values[key]
	return ok
}

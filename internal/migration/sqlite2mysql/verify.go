package sqlite2mysql

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type TableCount struct {
	Table     string
	DumpRows  int
	MySQLRows int64
}

func VerifyDump(db *gorm.DB, dump *Dump) (string, error) {
	if db == nil {
		return "", fmt.Errorf("mysql db is nil")
	}
	if dump == nil {
		return "", fmt.Errorf("dump is nil")
	}
	if err := validateDumpTables(dump); err != nil {
		return "", err
	}

	var (
		builder  strings.Builder
		hasError bool
	)

	for _, item := range DefaultPlans() {
		dumpRows := len(dump.Tables[item.Name])
		var mysqlRows int64
		if err := db.Table(item.Name).Count(&mysqlRows).Error; err != nil {
			return "", fmt.Errorf("count %s: %w", item.Name, err)
		}
		if dumpRows != int(mysqlRows) {
			hasError = true
		}
		builder.WriteString(fmt.Sprintf("%s\tdump=%d\tmysql=%d\n", item.Name, dumpRows, mysqlRows))
	}

	if hasError {
		return builder.String(), fmt.Errorf("row count mismatch detected")
	}
	return builder.String(), nil
}

func VerifyDumpFile(db *gorm.DB, path string) (string, error) {
	dump, err := LoadDump(path)
	if err != nil {
		return "", err
	}
	return VerifyDump(db, dump)
}

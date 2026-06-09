package sqlite2mysql

import (
	"encoding/json"
	"fmt"
	"os"
)

type Dump struct {
	Tables map[string][]map[string]interface{} `json:"tables"`
}

func LoadDump(path string) (*Dump, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read dump file: %w", err)
	}

	var dump Dump
	if err := json.Unmarshal(content, &dump); err != nil {
		return nil, fmt.Errorf("unmarshal dump file: %w", err)
	}
	if dump.Tables == nil {
		dump.Tables = map[string][]map[string]interface{}{}
	}
	return &dump, nil
}

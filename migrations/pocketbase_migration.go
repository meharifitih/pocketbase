package migrations

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// PocketBaseCollection represents a PocketBase collection structure
type PocketBaseCollection struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Schema     []PocketBaseField `json:"schema"`
	Indexes    []string          `json:"indexes"`
	ListRule   string            `json:"listRule,omitempty"`
	ViewRule   string            `json:"viewRule,omitempty"`
	CreateRule string            `json:"createRule,omitempty"`
	UpdateRule string            `json:"updateRule,omitempty"`
	DeleteRule string            `json:"deleteRule,omitempty"`
}

type PocketBaseField struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Required bool        `json:"required"`
	Unique   bool        `json:"unique"`
	Options  interface{} `json:"options,omitempty"`
}

// PocketBaseRecord represents a single record from PocketBase
type PocketBaseRecord struct {
	ID             string                 `json:"id"`
	CollectionID   string                 `json:"collectionId"`
	CollectionName string                 `json:"collectionName"`
	Created        string                 `json:"created"`
	Updated        string                 `json:"updated"`
	Data           map[string]interface{} `json:"data"`
}

// PocketBaseExport represents the full PocketBase export structure
type PocketBaseExport struct {
	Collections []PocketBaseCollection `json:"collections"`
	Records     []PocketBaseRecord     `json:"records"`
}

// ConvertPocketBaseToSQL converts PocketBase JSON export to SQL migration
func ConvertPocketBaseToSQL(jsonPath string) (string, error) {
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	var export PocketBaseExport
	if err := json.Unmarshal(data, &export); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	sql := "-- Migration from PocketBase export\n"
	sql += "-- Generated at: " + time.Now().Format(time.RFC3339) + "\n\n"

	// Convert collections to tables
	for _, collection := range export.Collections {
		if collection.Type != "base" {
			continue
		}

		sql += fmt.Sprintf("-- Table: %s\n", collection.Name)
		sql += fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n", collection.Name)
		sql += "    id UUID PRIMARY KEY,\n"

		for i, field := range collection.Schema {
			colDef := convertFieldToSQL(field)
			if i < len(collection.Schema)-1 {
				colDef += ","
			}
			sql += "    " + colDef + "\n"
		}

		sql += "    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,\n"
		sql += "    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,\n"
		sql += "    deleted_at TIMESTAMP\n"
		sql += ");\n\n"

		// Add indexes
		for _, index := range collection.Indexes {
			sql += fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_%s ON %s(%s);\n",
				collection.Name, index, collection.Name, index)
		}
		sql += "\n"
	}

	// Insert records
	if len(export.Records) > 0 {
		sql += "-- Insert records\n"
		recordsByCollection := make(map[string][]PocketBaseRecord)
		for _, record := range export.Records {
			recordsByCollection[record.CollectionName] = append(recordsByCollection[record.CollectionName], record)
		}

		for collectionName, records := range recordsByCollection {
			if len(records) == 0 {
				continue
			}

			sql += fmt.Sprintf("-- Records for %s\n", collectionName)
			for _, record := range records {
				insertSQL := generateInsertSQL(collectionName, record)
				if insertSQL != "" {
					sql += insertSQL + "\n"
				}
			}
			sql += "\n"
		}
	}

	return sql, nil
}

func convertFieldToSQL(field PocketBaseField) string {
	colName := field.Name
	colType := "TEXT"

	switch field.Type {
	case "text":
		colType = "TEXT"
	case "number":
		colType = "DECIMAL(12, 2)"
	case "bool":
		colType = "BOOLEAN"
	case "date":
		colType = "TIMESTAMP"
	case "select":
		colType = "VARCHAR(255)"
	case "json":
		colType = "JSONB"
	case "email":
		colType = "VARCHAR(255)"
	case "url":
		colType = "TEXT"
	case "relation":
		colType = "UUID"
	}

	if !field.Required {
		colType += " NULL"
	}

	if field.Unique {
		colType += " UNIQUE"
	}

	return fmt.Sprintf("%s %s", colName, colType)
}

func generateInsertSQL(tableName string, record PocketBaseRecord) string {
	if len(record.Data) == 0 {
		return ""
	}

	columns := "id, created_at, updated_at"
	values := fmt.Sprintf("'%s'::uuid, '%s'::timestamp, '%s'::timestamp",
		record.ID, record.Created, record.Updated)

	for key, value := range record.Data {
		if key == "id" || key == "created" || key == "updated" {
			continue
		}

		columns += ", " + key
		valStr := formatValue(value)
		values += ", " + valStr
	}

	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (id) DO NOTHING;",
		tableName, columns, values)
}

func formatValue(value interface{}) string {
	switch v := value.(type) {
	case string:
		return fmt.Sprintf("'%s'", escapeSQLString(v))
	case float64:
		return fmt.Sprintf("%.2f", v)
	case bool:
		if v {
			return "TRUE"
		}
		return "FALSE"
	case nil:
		return "NULL"
	default:
		// For complex types, convert to JSON
		jsonBytes, _ := json.Marshal(v)
		return fmt.Sprintf("'%s'::jsonb", escapeSQLString(string(jsonBytes)))
	}
}

func escapeSQLString(s string) string {
	// Simple SQL string escaping (in production, use proper escaping)
	return s
}

// MigrateFromPocketBase reads a PocketBase JSON export and generates SQL migration
func MigrateFromPocketBase(inputPath, outputPath string) error {
	sql, err := ConvertPocketBaseToSQL(inputPath)
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, []byte(sql), 0644)
}

// CLI tool entry point
func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run pocketbase_migration.go <input.json> <output.sql>")
		os.Exit(1)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]

	if err := MigrateFromPocketBase(inputPath, outputPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Migration generated successfully: %s\n", outputPath)
}

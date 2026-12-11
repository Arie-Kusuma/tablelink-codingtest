package querier

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"gopkg.in/guregu/null.v4"
)

// ToSQLValue converts various nullable types to their SQL representation
func ToSQLValue(value interface{}) interface{} {
	switch v := value.(type) {
	case null.String:
		if !v.Valid {
			return nil
		}
		if v.String == "" {
			return nil
		}
		return v.String
	case null.Int:
		if !v.Valid {
			return nil
		}
		return v.Int64
	case null.Float:
		if !v.Valid {
			return nil
		}
		return v.Float64
	case null.Bool:
		if !v.Valid {
			return nil
		}
		return v.Bool
	case null.Time:
		if !v.Valid {
			return nil
		}
		return v.Time
	case sql.NullString:
		if !v.Valid {
			return nil
		}
		if v.String == "" {
			return nil
		}
		return v.String
	case []byte:
		if len(v) == 0 {
			return nil
		}
		return string(v)
	default:
		if str, ok := value.(string); ok && str == "" {
			return nil
		}
		return value
	}
}

// parseDBTag parses the db tag and returns column name and default value if any
func parseDBTag(tag string) (column string, defaultValue string, hasDefault bool) {
	parts := strings.Split(tag, ",")
	if len(parts) == 0 {
		return "", "", false
	}

	column = parts[0]
	for _, part := range parts[1:] {
		if strings.HasPrefix(part, "default=") {
			defaultValue = strings.TrimPrefix(part, "default=")
			hasDefault = true
			break
		}
	}
	return
}

// extractValueWithDefault extracts value from field, considering default value if specified
func extractValueWithDefault(v reflect.Value, defaultValue string) interface{} {
	switch v.Type() {
	case reflect.TypeOf(null.String{}):
		ns := v.Interface().(null.String)
		if !ns.Valid || ns.String == "" {
			if defaultValue != "" {
				return defaultValue
			}
			return nil
		}
		return ns.String
	case reflect.TypeOf(null.Int{}):
		ni := v.Interface().(null.Int)
		if !ni.Valid {
			if defaultValue != "" {
				return defaultValue
			}
			return nil
		}
		return ni.Int64
	case reflect.TypeOf(null.Float{}):
		nf := v.Interface().(null.Float)
		if !nf.Valid {
			if defaultValue != "" {
				return defaultValue
			}
			return nil
		}
		return nf.Float64
	case reflect.TypeOf(null.Bool{}):
		nb := v.Interface().(null.Bool)
		if !nb.Valid {
			if defaultValue != "" {
				return defaultValue
			}
			return nil
		}
		return nb.Bool
	case reflect.TypeOf(null.Time{}):
		nt := v.Interface().(null.Time)
		if !nt.Valid {
			if defaultValue != "" {
				return defaultValue
			}
			return nil
		}
		return nt.Time
	case reflect.TypeOf(sql.NullString{}):
		ns := v.Interface().(sql.NullString)
		if !ns.Valid || ns.String == "" {
			if defaultValue != "" {
				return defaultValue
			}
			return nil
		}
		return ns.String
	default:
		// For non-nullable types (like string, int, etc.)
		if v.IsZero() && defaultValue != "" {
			return defaultValue // Return default value if field is zero and has default value
		}
		if !v.IsZero() {
			return v.Interface() // Return actual value if field is not zero
		}
		if defaultValue != "" {
			return defaultValue // Return default value if field is zero and has default value
		}
		return v.Interface() // Return zero value if no default value specified
	}
}

// columnValue represents a column and its value
type columnValue struct {
	column string
	value  interface{}
}

// BuildInsertQuery automatically builds an insert query from a struct
func BuildInsertQuery(builder sq.StatementBuilderType, table string, model interface{}) (string, []interface{}, error) {
	// Use map to prevent duplicate columns
	columnMap := make(map[string]interface{})

	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	t := v.Type()
	processFields(t, v, columnMap)

	// Add CreateDt for insert operations
	columnMap["CreateDt"] = time.Now()

	// Convert map to slices for SQL builder
	columns := make([]string, 0, len(columnMap))
	values := make([]interface{}, 0, len(columnMap))

	for col, val := range columnMap {
		columns = append(columns, col)
		values = append(values, val)
	}

	sql := builder.Insert(table).
		Columns(columns...).
		Values(values...)

	return sql.ToSql()
}

// processFields processes struct fields and adds them to columnMap
func processFields(t reflect.Type, v reflect.Value, columnMap map[string]interface{}) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Handle embedded structs
		if field.Anonymous {
			embeddedType := field.Type
			if embeddedType.Kind() == reflect.Ptr {
				embeddedType = embeddedType.Elem()
			}
			processFields(embeddedType, value, columnMap)
			continue
		}

		// Get db tag
		dbTag := field.Tag.Get("db")
		if dbTag == "" || dbTag == "-" {
			continue
		}

		// Extract column name and default value from db tag
		colName, defaultValue, hasDefault := parseDBTag(dbTag)
		if colName == "" {
			continue
		}

		// Only add if not already present
		if _, exists := columnMap[colName]; !exists {
			// For string fields with default values, use default if field is empty
			if hasDefault {
				if str, ok := value.Interface().(string); ok && str == "" {
					columnMap[colName] = defaultValue
					continue
				}
			}
			columnMap[colName] = ToSQLValue(value.Interface())
		}
	}
}

// UpdateOption represents options for building update queries
type UpdateOption struct {
	// Columns to update. If empty, all columns with db tags will be updated
	Columns []string
	// Where conditions for the update query
	Where map[string]interface{}
}

// BuildUpdateQuery automatically builds an update query from a struct
// Example usage:
//
//	opt := UpdateOption{
//	    Columns: []string{"Status", "CancelInd", "CancelReason"},
//	    Where: map[string]interface{}{"DocNo": docNo},
//	}
//	sql, args, err := BuildUpdateQuery(builder, "table", model, opt)
func BuildUpdateQuery(builder sq.StatementBuilderType, table string, model interface{}, opt UpdateOption) (string, []interface{}, error) {
	// Use map to prevent duplicate columns
	updateMap := make(map[string]interface{})

	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	t := v.Type()

	// If no specific columns are provided, we'll collect all fields with db tags
	updateAll := len(opt.Columns) == 0

	// Create a map for faster column lookup
	columnsMap := make(map[string]bool)
	for _, col := range opt.Columns {
		columnsMap[col] = true
	}

	processFieldsForUpdate(t, v, updateMap, updateAll, columnsMap)

	// Add LastUpDt for update operations
	updateMap["LastUpDt"] = time.Now()

	// Build the update query
	query := builder.Update(table)

	// Set the values
	for col, val := range updateMap {
		query = query.Set(col, val)
	}

	// Add where conditions
	for col, val := range opt.Where {
		query = query.Where(sq.Eq{col: val})
	}

	return query.ToSql()
}

// processFieldsForUpdate processes struct fields for update query
func processFieldsForUpdate(t reflect.Type, v reflect.Value, updateMap map[string]interface{}, updateAll bool, columnsMap map[string]bool) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Handle embedded structs
		if field.Anonymous {
			embeddedType := field.Type
			if embeddedType.Kind() == reflect.Ptr {
				embeddedType = embeddedType.Elem()
			}
			processFieldsForUpdate(embeddedType, value, updateMap, updateAll, columnsMap)
			continue
		}

		// Get db tag
		dbTag := field.Tag.Get("db")
		if dbTag == "" || dbTag == "-" {
			continue
		}

		// Extract column name and default value from db tag
		colName, defaultValue, _ := parseDBTag(dbTag)
		if colName == "" {
			continue
		}

		// Check if this field should be updated
		if !updateAll && !columnsMap[colName] {
			continue
		}

		// Only add if not already present
		if _, exists := updateMap[colName]; !exists {
			updateMap[colName] = extractValueWithDefault(value, defaultValue)
		}
	}
}

// extractEmbeddedFields extracts value from field, considering default value if specified
func extractEmbeddedFields(v reflect.Value) ([]string, []interface{}) {
	columns := make([]string, 0)
	values := make([]interface{}, 0)

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Handle nested embedded structs
		if field.Anonymous {
			nestedColumns, nestedValues := extractEmbeddedFields(value)
			columns = append(columns, nestedColumns...)
			values = append(values, nestedValues...)
			continue
		}

		dbTag := field.Tag.Get("db")
		if dbTag == "" || dbTag == "-" {
			continue
		}

		colName := strings.Split(dbTag, ",")[0]
		if colName == "" {
			continue
		}

		columns = append(columns, colName)
		values = append(values, extractValue(value))
	}

	return columns, values
}

func extractValue(v reflect.Value) interface{} {
	switch v.Type() {
	case reflect.TypeOf(null.String{}):
		ns := v.Interface().(null.String)
		if !ns.Valid || ns.String == "" {
			return nil
		}
		return ns.String
	case reflect.TypeOf(null.Int{}):
		ni := v.Interface().(null.Int)
		if !ni.Valid {
			return nil
		}
		return ni.Int64
	case reflect.TypeOf(null.Float{}):
		nf := v.Interface().(null.Float)
		if !nf.Valid {
			return nil
		}
		return nf.Float64
	case reflect.TypeOf(null.Bool{}):
		nb := v.Interface().(null.Bool)
		if !nb.Valid {
			return nil
		}
		return nb.Bool
	case reflect.TypeOf(null.Time{}):
		nt := v.Interface().(null.Time)
		if !nt.Valid {
			return nil
		}
		return nt.Time
	case reflect.TypeOf(sql.NullString{}):
		ns := v.Interface().(sql.NullString)
		if !ns.Valid || ns.String == "" {
			return nil
		}
		return ns.String
	default:
		return v.Interface()
	}
}

func TenantTableSchema(schema, tableName string) string {
	return fmt.Sprintf(`"%s".%s`, schema, tableName)
}

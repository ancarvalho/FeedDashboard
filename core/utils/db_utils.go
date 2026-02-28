package utils

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
)

var matchFirstCap = regexp.MustCompile("(.)([A-Z][a-z]+)")
var matchAllCap = regexp.MustCompile("([a-z0-9])([A-Z])")

func ToSnakeCase(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}

func GenerateCreateTableSQL(tableName string, s interface{}) (string, error) {
	st := reflect.TypeOf(s)
	if st.Kind() == reflect.Ptr {
		st = st.Elem()
	}
	if st.Kind() != reflect.Struct {
		return "", fmt.Errorf("expected a struct or pointer to struct, got %s for table %s", st.Kind(), tableName)
	}

	var columns []string
	columns = append(columns, "`specific_config_id` TEXT PRIMARY KEY")
	hasLastFetchedAtField := false

	for i := 0; i < st.NumField(); i++ {
		field := st.Field(i)
		if !field.IsExported() {
			continue
		}

		columnName := ToSnakeCase(field.Name)
		columnDef := columnName
		columnType := "TEXT"
		constraints := ""

		tag := field.Tag.Get("db")
		if tag != "" {
			parts := strings.Split(tag, ",")
			if parts[0] != "" {
				columnDef = parts[0]
			}
			if columnDef == "-" {
				continue
			}
			if len(parts) > 1 {
				constraints = " " + strings.Join(parts[1:], " ")
			}
		}

		if columnDef == "specific_config_id" {
			continue
		}

		if columnDef == "last_fetched_at" {
			hasLastFetchedAtField = true
		}

		switch field.Type.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			columnType = "INTEGER"
		case reflect.Float32, reflect.Float64:
			columnType = "REAL"
		case reflect.Bool:
			columnType = "INTEGER"
		case reflect.String:
			columnType = "TEXT"
		case reflect.Slice, reflect.Map:
			if field.Type.Elem().Kind() == reflect.Uint8 {
				columnType = "BLOB"
			} else {
				columnType = "TEXT"
			}
		default:
			if field.Type == reflect.TypeOf(time.Time{}) {
				columnType = "INTEGER"
			} else if field.Type.Kind() == reflect.Struct {
				columnType = "TEXT"
			}
		}
		columns = append(columns, fmt.Sprintf("`%s` %s%s", columnDef, columnType, constraints))
	}

	if len(columns) == 1 && strings.HasPrefix(columns[0], "`specific_config_id`") {

	} else if len(columns) == 0 {
		return "", fmt.Errorf("no columns defined for table %s (struct: %s)", tableName, st.Name())
	}

	if !hasLastFetchedAtField {
		columns = append(columns, "`last_fetched_at` INTEGER")
	}

	return fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s` (%s);", tableName, strings.Join(columns, ", ")), nil
}

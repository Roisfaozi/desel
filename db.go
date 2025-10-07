package desel

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"  // MySQL & MariaDB
	_ "github.com/lib/pq"               // PostgreSQL
	_ "github.com/mattn/go-sqlite3"     // SQLite
	_ "github.com/microsoft/go-mssqldb" // SQL Server
)

// GetAllTableNames retrieves all table names from the specified database.
//
// Parameters:
//   - db (*sql.DB): The database connection.
//   - dbName (string): The name of the database.
//
// Returns:
//   - []string: A slice of table names.
//   - error: An error if the query fails.
func GetAllTableNames(db *sql.DB, dbName string) ([]string, error) {
	rows, err := db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = ?", dbName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var t string
		rows.Scan(&t)
		tables = append(tables, t)
	}
	return tables, nil
}

// GetTableData retrieves all data from the specified table in the database.
//
// Parameters:
//   - db (*sql.DB): The database connection.
//   - table (string): The name of the table.
//
// Returns:
//   - []map[string]interface{}: A slice of maps representing each row of data in the table.
//   - []string: A slice of column names.
//   - error: An error if the query fails.
func GetTableData(db *sql.DB, table string) ([]map[string]interface{}, []string, error) {
	rows, err := db.Query(fmt.Sprintf("SELECT * FROM `%s`", table))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	data := []map[string]interface{}{}
	for rows.Next() {
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range cols {
			valuePtrs[i] = &values[i]
		}
		rows.Scan(valuePtrs...)
		rowMap := make(map[string]interface{})
		for i, col := range cols {
			rowMap[col] = values[i]
		}
		data = append(data, rowMap)
	}
	return data, cols, nil
}

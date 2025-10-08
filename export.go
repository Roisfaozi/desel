package desel

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExportToExcel exports data from database to Excel file.
// It will export all tables in the database if selectedTables is empty.
// If selectedTables is not empty, it will only export the tables specified in the slice.
// The function will return an error if there is any error during the export process.
// The function will log the progress of the export process.
// The function will also log the time it takes to complete the export process.
func ExportToExcel(db *sql.DB, dbName string, outFile string, selectedTables []string) error {
	start := time.Now()
	log.Printf("🔹 Start export at %s", start.Format(time.RFC3339))

	f := excelize.NewFile()

	var tables []string
	var err error
	if len(selectedTables) > 0 {
		tables = selectedTables
	} else {
		tables, err = GetAllTableNames(db, dbName)
		if err != nil {
			return fmt.Errorf("Failed to get table names: %w", err)
		}
	}

	for _, table := range tables {
		data, cols, err := GetTableData(db, table)
		if err != nil {
			log.Printf("⚠️ Failed to get table %s: %v", table, err)
			continue
		}
		f.NewSheet(table)
		f.SetSheetRow(table, "A1", &cols)
		for i, row := range data {
			values := make([]interface{}, len(cols))
			for j, col := range cols {
				values[j] = row[col]
			}
			cell, _ := excelize.CoordinatesToCellName(1, i+2)
			f.SetSheetRow(table, cell, &values)
		}
		log.Printf("✅ Tabel %s exported (%d line)", table, len(data))
	}

	f.DeleteSheet("Sheet1")
	if err := f.SaveAs(outFile); err != nil {
		return fmt.Errorf("Failed to save Excel file: %w", err)
	}

	log.Printf("🏁 Finish Export Excel file %v", time.Since(start))
	return nil
}

// ExportToCSV exports data from database to CSV files.
//
// Parameters:
//   - db (*sql.DB): The database connection.
//   - database (string): The name of the database.
//   - outputDir (string): The directory to save the CSV files.
//   - selectedTables ([]string): A slice of table names to export. If empty, all tables in the database will be exported.
//
// Returns:
//   - error: An error if the export process fails.

func ExportToCSV(db *sql.DB, database string, outputDir string, selectedTables []string) error {
	start := time.Now()
	log.Printf("🔹 Start Export CSV at %s", start.Format(time.RFC3339))

	// Pastikan folder output ada
	if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
		return fmt.Errorf("Failed to create output directory: %v", err)
	}

	// Ambil daftar tabel jika tidak spesifik
	if len(selectedTables) == 0 {
		var err error
		selectedTables, err = GetAllTableNames(db, database)
		if err != nil {
			return fmt.Errorf("Failed to get table names: %v", err)
		}
	}

	for _, table := range selectedTables {
		if err := exportTableToCSV(db, table, filepath.Join(outputDir, table+".csv")); err != nil {
			log.Printf("❌ Failed to export table %s: %v", table, err)
			continue
		}
		log.Printf("✅ Tabel %s exported", table)
	}

	log.Printf("🏁 Finish export CSV in %v\n", time.Since(start))
	return nil
}

// exportTableToCSV exports data from a table to a CSV file.
//
// Parameters:
//   - db (*sql.DB): The database connection.
//   - tableName (string): The name of the table.
//   - outputPath (string): The path to the output CSV file.
//
// Returns:
//   - error: An error if the export process fails.
func exportTableToCSV(db *sql.DB, tableName, outputPath string) error {
	rows, err := db.Query(fmt.Sprintf("SELECT * FROM `%s`", tableName))
	if err != nil {
		return fmt.Errorf("query tabel %s failed: %v", tableName, err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("Failed to get column names: %v", err)
	}

		if err := os.MkdirAll(filepath.Dir(outputPath), os.ModePerm); err != nil {
		return fmt.Errorf("Failed to create output directory: %v", err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("Failed to create output file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write(cols); err != nil {
		return fmt.Errorf("Failed to write header: %v", err)
	}

	values := make([]interface{}, len(cols))
	valuePtrs := make([]interface{}, len(cols))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	rowCount := 0
	for rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			return fmt.Errorf("Failed to scan row: %v", err)
		}

		record := make([]string, len(cols))
		for i, v := range values {
			if v == nil {
				record[i] = ""
			} else {
				record[i] = fmt.Sprintf("%v", v)
			}
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("Failed to write record: %v", err)
		}
		rowCount++
	}
	log.Printf("📄 Tabel %s exported seccessful (%d lines)", tableName, rowCount)
	return nil
}
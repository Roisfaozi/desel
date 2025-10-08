package desel

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// ImportFromExcel imports data from Excel file into database.
// This function will execute INSERT statement for each row in Excel file.
// If any error occurs during the import process, it will be logged.
// The function will return an error if the Excel file cannot be opened or if there is any error during the import process.
func ImportFromExcel(db *sql.DB, excelPath string) error {
	start := time.Now()
	log.Printf("🔹 Start import at %s", start.Format(time.RFC3339))

	f, err := excelize.OpenFile(excelPath)
	if err != nil {
		return fmt.Errorf("Failed to open excel file: %w", err)
	}
	defer f.Close()

	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil || len(rows) < 2 {
			continue
		}

		headers := rows[0]
		tx, _ := db.Begin()
		stmt := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)", sheet,
			joinStrings(headers, ","),
			makePlaceholders(len(headers)),
		)

		for _, row := range rows[1:] {
			values := make([]interface{}, len(headers))
			for i := range headers {
				if i < len(row) {
					values[i] = row[i]
				} else {
					values[i] = nil
				}
			}
			if _, err := tx.Exec(stmt, values...); err != nil {
				log.Printf("⚠️ Failed insert at line %s: %v", sheet, err)
			}
		}
		tx.Commit()
		log.Printf("✅ Tabel %s imported (%d line)", sheet, len(rows)-1)
	}

	log.Printf("🏁 Finish import at %v", time.Since(start))
	return nil
}

// ImportFromCSV imports data from a CSV file into a database.
//
// Parameters:
//   - db (*sql.DB): The database connection.
//   - inputDir (string): The directory containing the CSV files.
//
// Returns:
//   - error: An error if the import process fails.

func ImportFromCSV(db *sql.DB, inputDir string,excludedCols []string) error {
	start := time.Now()
	log.Printf("🔹 Start import CSV at %s", start.Format(time.RFC3339))

	files, err := os.ReadDir(inputDir)
	if err != nil {
		return fmt.Errorf("Failed open CSV file foleder: %v", err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".csv") {
			continue
		}

		tableName := strings.TrimSuffix(file.Name(), ".csv")
		filePath := filepath.Join(inputDir, file.Name())

		if err := importCSVToTable(db, tableName, filePath, excludedCols); err != nil {
			log.Printf("❌ Failed Import tabel %s: %v", tableName, err)
			continue
		}
		log.Printf("✅ Tabel %s imported success", tableName)
	}

	log.Printf("🏁 Finish import CSV in %v\n", time.Since(start))
	return nil
}


// importCSVToTable imports data from a CSV file into a table in a database.
//
// Parameters:
//   - db (*sql.DB): The database connection.
//   - tableName (string): The name of the table.
//   - filePath (string): The path to the CSV file.
//
// Returns:
//   - error: An error if the import process fails.
func importCSVToTable(db *sql.DB, tableName, filePath string,excludedCols []string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("Failed to open file: %v", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("Failed to open CSV: %v", err)
	}

	if len(records) < 2 {
		return fmt.Errorf("Invalid VSC file or empty: %s", filePath)
	}

	allColumns := records[0]
	includedIdx := make([]int, 0)
	includedCols := make([]string, 0)

	excluded := make(map[string]bool)
	for _, c := range excludedCols {
		excluded[strings.ToLower(c)] = true
	}

	for i, col := range allColumns {
		if !excluded[strings.ToLower(col)] {
			includedIdx = append(includedIdx, i)
			includedCols = append(includedCols, col)
		}
	}

	if len(includedCols) == 0 {
		return fmt.Errorf("No valid columns to import for table %s", tableName)
	}

	placeholders := make([]string, len(includedCols))
	for i := range placeholders {
		placeholders[i] = "?"
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("Failed start transaction: %v", err)
	}

	stmt, err := tx.Prepare(fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)",
		tableName,
		strings.Join(includedCols, ", "),
		strings.Join(placeholders, ", "),
	))
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("Failed prepare statement: %v", err)
	}
	defer stmt.Close()

	for _, row := range records[1:] {
		values := make([]interface{}, len(includedIdx))
		for i, idx := range includedIdx {
			values[i] = row[idx]
		}

		if _, err := stmt.Exec(values...); err != nil {
			log.Printf("⚠️  Failed insert in table %s: %v", tableName, err)
			continue
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("Failed commit transaction: %v", err)
	}
	return nil
}
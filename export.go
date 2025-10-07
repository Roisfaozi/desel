package desel

import (
	"database/sql"
	"fmt"
	"log"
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
	log.Printf("🔹 Export dimulai pada %s", start.Format(time.RFC3339))

	f := excelize.NewFile()

	var tables []string
	var err error
	if len(selectedTables) > 0 {
		tables = selectedTables
	} else {
		tables, err = GetAllTableNames(db, dbName)
		if err != nil {
			return fmt.Errorf("gagal ambil daftar tabel: %w", err)
		}
	}

	for _, table := range tables {
		data, cols, err := GetTableData(db, table)
		if err != nil {
			log.Printf("⚠️ Gagal baca tabel %s: %v", table, err)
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
		log.Printf("✅ Tabel %s diekspor (%d baris)", table, len(data))
	}

	f.DeleteSheet("Sheet1")
	if err := f.SaveAs(outFile); err != nil {
		return fmt.Errorf("gagal menyimpan file: %w", err)
	}

	log.Printf("🏁 Export selesai dalam %v", time.Since(start))
	return nil
}

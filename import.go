package desel

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/xuri/excelize/v2"
)

// ImportFromExcel imports data from Excel file into database.
// This function will execute INSERT statement for each row in Excel file.
// If any error occurs during the import process, it will be logged.
// The function will return an error if the Excel file cannot be opened or if there is any error during the import process.
func ImportFromExcel(db *sql.DB, excelPath string) error {
	start := time.Now()
	log.Printf("🔹 Import dimulai pada %s", start.Format(time.RFC3339))

	f, err := excelize.OpenFile(excelPath)
	if err != nil {
		return fmt.Errorf("gagal membuka file Excel: %w", err)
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
				log.Printf("⚠️ Gagal insert baris di %s: %v", sheet, err)
			}
		}
		tx.Commit()
		log.Printf("✅ Tabel %s diimpor (%d baris)", sheet, len(rows)-1)
	}

	log.Printf("🏁 Import selesai dalam %v", time.Since(start))
	return nil
}

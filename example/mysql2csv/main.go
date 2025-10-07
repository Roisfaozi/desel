package main

import (
	"log"

	"github.com/Roisfaozi/desel"
)

func main() {
	cfg := desel.Config{
		Driver:   "mysql",
		DSN:      "root:password@tcp(127.0.0.1:3306)/testdb?parseTime=true",
	}

	db, err := cfg.NewDB()
	if err != nil {
		log.Fatalf("Failed connect to DB: %v", err)
	}
	defer db.Close()

	// 📤 EXPORT CSV
	if err := desel.ExportToCSV(db, "testdb", "./csv_export", nil); err != nil {
		log.Fatal("Failed export to CSV:", err)
	}

	// 📥 IMPORT CSV
	if err := desel.ImportFromCSV(db, "./csv_export"); err != nil {
		log.Fatal("Failed import from CSV:", err)
	}

	log.Println("✅ All done!")
}
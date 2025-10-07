package main

import (
	"log"
	"time"

	"github.com/Roisfaozi/desel"
)

var DB_NAME string
var EXCEL_NAME string

func main() {
	cfg := desel.Config{
		Driver: "postgres",
		DSN:    "postgres://user:pass@localhost:5432/testdb?sslmode=disable",
	}

	db, err := cfg.NewDB()
	if err != nil {
		log.Fatalf("Gagal konek ke DB: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Gagal ping DB: %v", err)
	}

	start := time.Now()
	log.Println("Export dimulai pada:", start.Format("2006-01-02 15:04:05"))

	// 🧩 Export semua tabel di database `testdb`
	if err := desel.ExportToExcel(db, DB_NAME, EXCEL_NAME, nil); err != nil {
		log.Fatalf("Gagal export semua tabel: %v", err)
	}

	// ✅ Export hanya tabel tertentu
	if err := desel.ExportToExcel(db, "qms_bithealth", EXCEL_NAME,
		[]string{"accesses", "permissions", "role_access", "role_permissions", "roles"}); err != nil {
		log.Fatal(err)
	}
	end := time.Now()
	log.Println("Export selesai pada:", end.Format("2006-01-02 15:04:05"))
	log.Printf("Durasi total: %s\n", end.Sub(start))
}

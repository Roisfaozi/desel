package main

import (
	"log"

	"github.com/Roisfaozi/desel"
)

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

	if err := desel.ImportFromExcel(db, "export_all.xlsx"); err != nil {
		log.Fatalf("Gagal import Excel: %v", err)
	}

}

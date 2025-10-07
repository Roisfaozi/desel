package desel

import (
	"database/sql"
	"fmt"
	"strings"
)

type Config struct {
	Driver string // "mysql", "postgres", dll
	DSN    string // contoh: user:pass@tcp(localhost:3306)/dbname
}

// NewDB creates a generic database connection based on the configuration.
//
// Parameters:
//   - c (*Config): The configuration object.
//
// Returns:
//   - *sql.DB: The database connection.
//   - error: An error if the connection fails.

func (c *Config) NewDB() (*sql.DB, error) {
	db, err := sql.Open(c.Driver, c.DSN)
	if err != nil {
		return nil, fmt.Errorf("gagal konek ke database: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("gagal ping database: %w", err)
	}
	return db, nil
}


// DetectDriver detects the database driver based on the connection string.
//
// Parameters:
//   - dsn (string): The connection string.
//
// Returns:
//   - string: The detected database driver.

func DetectDriver(dsn string) string {
	if strings.HasPrefix(dsn, "postgres://") {
		return "postgres"
	} else if strings.HasPrefix(dsn, "mysql://") {
		return "mysql"
	} else if strings.HasPrefix(dsn, "sqlite:") {
		return "sqlite3"
	} else if strings.HasPrefix(dsn, "sqlserver://") {
		return "sqlserver"
	}
	return "mysql" // default fallback
}

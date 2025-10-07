# Desel

`desel` is a Go library that provides robust utilities for bidirectional data transfer between databases and Excel files. It supports multiple database engines and handles large datasets efficiently.

## Features

- Export database tables to Excel files
- Import Excel files into database tables
- Support for multiple database engines:
  - MySQL/MariaDB
  - PostgreSQL
  - SQLite
  - Microsoft SQL Server
- Automatic driver detection from connection string
- Batch processing for large datasets
- Progress logging during operations
- Transaction support for data integrity

## Installation

Install the library using:

```shell
go get github.com/Roisfaozi/desel
```

## Usage

### Database Configuration

Create a database connection using the Config struct:

```go
cfg := desel.Config{
    Driver: "postgres", // "mysql", "postgres", "sqlite3", "sqlserver"
    DSN:    "postgres://user:pass@localhost:5432/dbname?sslmode=disable",
}

// Connect to database
db, err := cfg.NewDB()
if err != nil {
    log.Fatalf("Failed to connect: %v", err)
}
defer db.Close()
```

### Export to Excel

Export all tables:

```go
// Export all tables
if err := desel.ExportToExcel(db, "dbname", "output.xlsx", nil); err != nil {
    log.Fatalf("Export failed: %v", err)
}

// Export specific tables
tables := []string{"users", "products", "orders"}
if err := desel.ExportToExcel(db, "dbname", "output.xlsx", tables); err != nil {
    log.Fatalf("Export failed: %v", err)
}
```

### Import from Excel

Import data from Excel to database:

```go
if err := desel.ImportFromExcel(db, "input.xlsx"); err != nil {
    log.Fatalf("Import failed: %v", err)
}
```

## Supported Connection Strings

### MySQL

```
user:pass@tcp(localhost:3306)/dbname
```

### PostgreSQL

```
postgres://user:pass@localhost:5432/dbname?sslmode=disable
```

### SQLite

```
sqlite:/path/to/db.sqlite
```

### SQL Server

```
sqlserver://user:pass@localhost:1433?database=dbname
```

## Error Handling

The library provides detailed error messages and logging:

- Connection errors
- Table access errors
- Data type conversion errors
- File I/O errors

## Performance Considerations

- Uses transactions for batch imports
- Efficiently handles large datasets
- Progress logging for long-running operations
- Memory-efficient Excel file handling

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Support

For issues and feature requests, please use the GitHub issue tracker.

## Author

Created and maintained by [Rois Faozi](https://roisfaozi.com)

## Donations

If you find this project helpful, consider supporting its development:

[![PayPal](https://img.shields.io/badge/Donate-PayPal-blue.svg)](https://paypal.me/roisfaozi)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

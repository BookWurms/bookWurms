// A package database connects to postgresql backend
// its  its own package so any part of the backend can import it now
//
// for example:
// db, err ;= database.Connect()
// instead of: db, err := sql.Open("postgres", dsn) in main.
package database

import (
	"net/url"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func seedAll(db *gorm.DB, booksDir string) error {
	if err := seedAllBooks(db, booksDir); err != nil {
		return err
	}

	return nil
}

func Setup() (*gorm.DB, error) {
	urlStruct := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(os.Getenv("POSTGRES_USER"),
			os.Getenv("POSTGRES_PASSWORD")),
		Host:     "postgres-db:5432",
		Path:     os.Getenv("POSTGRES_DB"),
		RawQuery: "sslmode=disable",
	}

	db, err := gorm.Open(postgres.Open(urlStruct.String()),
		&gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}

	err = autoMigrateAll(db)
	if err != nil {
		return nil, err
	}

	err = seedAll(db, "/books")
	if err != nil {
		return nil, err
	}

	return db, nil
}

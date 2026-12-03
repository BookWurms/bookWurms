package database

import (
	"log"
	"time"

	"gorm.io/gorm"
)

type Book struct {
	ID              int64     `gorm:"primaryKey"`
	Title           string    `gorm:"type:text;not null"`
	Author          string    `gorm:"type:text;not null"`
	Summary         *string   `gorm:"type:text"`
	DescriptionHTML *string   `gorm:"column:description_html;type:text"`
	Cover           *string   `gorm:"type:text"`
	Ebook           string    `gorm:"type:text;not null;uniqueIndex"`
	ISBN            *string   `gorm:"column:isbn;type:text"`
	WordCount       *int32    `gorm:"type:integer"`
	SourceURL       *string   `gorm:"type:text;uniqueIndex"`
	CreatedAt       time.Time `gorm:"type:timestamptz;not null; default:now()"`
}

type User struct {
	ID           uint      `gorm:"primaryKey"`
	Email        string    `gorm:"not null;uniqueIndex;size:255"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         UserRole  `gorm:"type:varchar(10);not null;default:user"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

func autoMigrateAll(db *gorm.DB) error {
	if err := db.AutoMigrate(&User{}); err != nil {
		return err
	}
	if err := db.AutoMigrate(&Book{}); err != nil {
		return err
	}
	if err := db.AutoMigrate(&Session{}); err != nil {
		log.Fatal(err)
	}

	return nil
}

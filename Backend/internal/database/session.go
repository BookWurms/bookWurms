package database

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrNilSession              = errors.New("session cannot be nil")
	ErrInvalidSessionUserID    = errors.New("session user ID must be positive")
	ErrInvalidSessionTokenHash = errors.New("session token hash must be 64 characters")
	ErrInvalidSessionExpiry    = errors.New("session expiration must be set")
	ErrEmptySessionTokenHash   = errors.New("token hash cannot be empty")
)

type Session struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index"`
	TokenHash string    `gorm:"type:varchar(64);not null;uniqueIndex" json:"-"`
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"not null"`

	User User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

func MigrateSessions(db *gorm.DB) error {
	return db.AutoMigrate(&Session{})
}

func CreateSession(db *gorm.DB, session *Session) error {
	if session == nil {
		return ErrNilSession
	}

	if session.UserID == 0 {
		return ErrInvalidSessionUserID
	}

	if len(session.TokenHash) != 64 {
		return ErrInvalidSessionTokenHash
	}

	if session.ExpiresAt.IsZero() {
		return ErrInvalidSessionExpiry
	}

	return db.Create(session).Error
}

func GetSessionByTokenHash(db *gorm.DB, tokenHash string) (*Session, error) {
	if len(tokenHash) != 64 {
		return nil, ErrInvalidSessionTokenHash
	}

	var session Session

	result := db.Preload("User").Where("token_hash = ?", tokenHash).First(&session)
	if result.Error != nil {
		return nil, result.Error
	}

	return &session, nil
}

func DeleteSessionByID(db *gorm.DB, id uint) error {
	if id == 0 {
		return gorm.ErrRecordNotFound
	}

	result := db.Delete(&Session{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func DeleteSessionByTokenHash(db *gorm.DB, tokenHash string) error {
	if tokenHash == "" {
		return ErrEmptySessionTokenHash
	}

	return db.Where("token_hash = ?", tokenHash).
		Delete(&Session{}).Error
}

func DeleteExpiredSessions(db *gorm.DB) (int64, error) {
	result := db.Where("expires_at <= NOW()").Delete(&Session{})

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}

func GetActiveSessionByTokenHash(db *gorm.DB, tokenHash string) (*Session, error) {
	if tokenHash == "" {
		return nil, ErrEmptySessionTokenHash
	}

	var session Session

	result := db.Where(
		"token_hash = ? AND expires_at > ?",
		tokenHash,
		time.Now().UTC(),
	).First(&session)

	if result.Error != nil {
		return nil, result.Error
	}

	return &session, nil
}

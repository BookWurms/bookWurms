package database

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

func openSessionTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := openTestDB(t)

	if err := MigrateSessions(db); err != nil {
		t.Fatalf("failed to migrate sessions: %v", err)
	}

	return db
}

func createTestSession(t *testing.T, db *gorm.DB, userID uint, tokenHash string) *Session {
	t.Helper()

	session := &Session{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}

	if err := CreateSession(db, session); err != nil {
		t.Fatalf("failed to create test session: %v", err)
	}

	t.Cleanup(func() {
		db.Unscoped().Delete(session)
	})

	return session
}

func TestCreateSession(t *testing.T) {
	db := openSessionTestDB(t)
	user := createTestUser(t, db)

	session := &Session{
		UserID:    user.ID,
		TokenHash: strings.Repeat("a", 64),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}

	if err := CreateSession(db, session); err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	if session.ID == 0 {
		t.Error("expected session ID to be assigned")
	}

	t.Cleanup(func() {
		db.Unscoped().Delete(session)
	})
}

func TestCreateSessionRejectsInvalidInput(t *testing.T) {
	db := openSessionTestDB(t)
	user := createTestUser(t, db)

	tests := []struct {
		name    string
		session *Session
		wantErr error
	}{
		{
			name:    "nil session",
			session: nil,
			wantErr: ErrNilSession,
		},
		{
			name: "zero user ID",
			session: &Session{
				TokenHash: strings.Repeat("a", 64),
				ExpiresAt: time.Now().Add(time.Hour),
			},
			wantErr: ErrInvalidSessionUserID,
		},
		{
			name: "invalid token hash",
			session: &Session{
				UserID:    user.ID,
				TokenHash: "invalid",
				ExpiresAt: time.Now().Add(time.Hour),
			},
			wantErr: ErrInvalidSessionTokenHash,
		},
		{
			name: "missing expiration",
			session: &Session{
				UserID:    user.ID,
				TokenHash: strings.Repeat("a", 64),
			},
			wantErr: ErrInvalidSessionExpiry,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CreateSession(db, tt.session)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCreateSessionRejectsDuplicateTokenHash(t *testing.T) {
	db := openSessionTestDB(t)
	user := createTestUser(t, db)

	tokenHash := strings.Repeat("a", 64)

	createTestSession(t, db, user.ID, tokenHash)

	duplicateSession := &Session{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}

	err := CreateSession(db, duplicateSession)

	if err == nil {
		t.Fatal("expected duplicate token hash error, got nil")
	}
}

func TestGetSessionByTokenHash(t *testing.T) {
	db := openSessionTestDB(t)
	user := createTestUser(t, db)

	tokenHash := strings.Repeat("b", 64)

	createdSession := createTestSession(t, db, user.ID, tokenHash)

	session, err := GetSessionByTokenHash(db, tokenHash)
	if err != nil {
		t.Fatalf("failed to retrieve session: %v", err)
	}

	if session.ID != createdSession.ID {
		t.Errorf("expected session ID %d, got %d",
			createdSession.ID, session.ID)
	}

	if session.UserID != user.ID {
		t.Errorf("expected user ID %d, got %d",
			user.ID, session.UserID)
	}

	if session.TokenHash != tokenHash {
		t.Errorf("expected token hash %q, got %q",
			tokenHash, session.TokenHash)
	}

	if session.User.ID != user.ID {
		t.Errorf("expected preloaded user ID %d, got %d",
			user.ID, session.User.ID)
	}

	if session.User.Email != user.Email {
		t.Errorf("expected preloaded user email %q, got %q",
			user.Email, session.User.Email)
	}
}

func TestGetSessionByTokenHashNotFound(t *testing.T) {
	db := openSessionTestDB(t)

	tokenHash := strings.Repeat("f", 64)

	_, err := GetSessionByTokenHash(db, tokenHash)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected gorm.ErrRecordNotFound, got %v", err)
	}
}

func TestDeleteSessionByID(t *testing.T) {
	db := openSessionTestDB(t)
	user := createTestUser(t, db)

	tokenHash := strings.Repeat("c", 64)

	session := createTestSession(t, db, user.ID, tokenHash)

	if err := DeleteSessionByID(db, session.ID); err != nil {
		t.Fatalf("failed to delete session: %v", err)
	}

	_, err := GetSessionByTokenHash(db, tokenHash)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected gorm.ErrRecordNotFound after deletion, got %v", err)
	}
}

func TestDeleteSessionByIDNotFound(t *testing.T) {
	db := openSessionTestDB(t)

	/* Test zero ID */
	err := DeleteSessionByID(db, 0)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected gorm.ErrRecordNotFound for zero ID, got %v", err)
	}

	/* Test deleting an already deleted session */
	user := createTestUser(t, db)
	session := createTestSession(t, db, user.ID, strings.Repeat("d", 64))

	if err := DeleteSessionByID(db, session.ID); err != nil {
		t.Fatalf("failed to delete session: %v", err)
	}

	err = DeleteSessionByID(db, session.ID)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected gorm.ErrRecordNotFound for deleted session, got %v", err)
	}
}

func TestDeleteSessionByTokenHash(t *testing.T) {
	db := openSessionTestDB(t)

	user := User{
		Email:        fmt.Sprintf("session-test-%d@example.com", time.Now().UnixNano()),
		PasswordHash: "test-password-hash",
	}

	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	tokenHash := fmt.Sprintf("%064x", time.Now().UnixNano())

	session := Session{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(time.Hour),
	}

	if err := db.Create(&session).Error; err != nil {
		t.Fatalf("failed to create test session: %v", err)
	}

	if err := DeleteSessionByTokenHash(db, tokenHash); err != nil {
		t.Fatalf("failed to delete session: %v", err)
	}

	var found Session
	err := db.Where("token_hash = ?", tokenHash).First(&found).Error

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected session to be deleted, got error: %v", err)
	}

	unknownHash := fmt.Sprintf("%064x", time.Now().UnixNano()+1)

	if err := DeleteSessionByTokenHash(db, unknownHash); err != nil {
		t.Fatalf("expected no error when deleting unknown session: %v", err)
	}
}

func TestDeleteExpiredSessions(t *testing.T) {
	db := openSessionTestDB(t)

	user := User{
		Email:        fmt.Sprintf("cleanup-test-%d@example.com", time.Now().UnixNano()),
		PasswordHash: "test-password-hash",
	}

	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	var expiredSession Session
	var boundarySession Session
	var validSession Session

	var deleted int64

	err := db.Transaction(func(tx *gorm.DB) error {
		expiredSession = Session{
			UserID:    user.ID,
			TokenHash: fmt.Sprintf("%064x", time.Now().UnixNano()),
			ExpiresAt: time.Now().Add(-time.Hour),
		}

		if err := tx.Create(&expiredSession).Error; err != nil {
			return err
		}

		boundarySession = Session{
			UserID:    user.ID,
			TokenHash: fmt.Sprintf("%064x", time.Now().UnixNano()+1),
			ExpiresAt: time.Now(),
		}

		if err := tx.Create(&boundarySession).Error; err != nil {
			return err
		}

		if err := tx.Model(&Session{}).
			Where("id = ?", boundarySession.ID).
			Update("expires_at", gorm.Expr("NOW()")).Error; err != nil {
			return err
		}

		validSession = Session{
			UserID:    user.ID,
			TokenHash: fmt.Sprintf("%064x", time.Now().UnixNano()+2),
			ExpiresAt: time.Now().Add(time.Hour),
		}

		if err := tx.Create(&validSession).Error; err != nil {
			return err
		}

		var err error
		deleted, err = DeleteExpiredSessions(tx)
		return err
	})

	if err != nil {
		t.Fatalf("failed to delete expired sessions: %v", err)
	}
	if deleted != 2 {
		t.Fatalf("expected 2 deleted sessions, got %d", deleted)
	}

	var found Session
	err = db.First(&found, expiredSession.ID).Error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected expired session to be deleted, got error: %v", err)
	}

	err = db.First(&found, boundarySession.ID).Error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected boundary session to be deleted, got error: %v", err)
	}

	err = db.First(&found, validSession.ID).Error
	if err != nil {
		t.Fatalf("expected valid session to remain, got error: %v", err)
	}
}

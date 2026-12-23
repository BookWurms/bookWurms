package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"src/internal/auth"
	"src/internal/database"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

/* Opens the dedicated PostgreSQL test database and ensures that the required tables exist. */
func openMiddlewareTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to retrieve database connection: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("failed to ping test database: %v", err)
	}

	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("failed to close test database: %v", err)
		}
	})

	if err := db.AutoMigrate(
		&database.User{},
		&database.Session{},
	); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	return db
}

/*
Creates a user and an associated session in the test database.
Returns the user and the raw session token.
*/
func createMiddlewareTestSession(
	t *testing.T,
	db *gorm.DB,
	expiresAt time.Time,
) (*database.User, string) {
	t.Helper()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	user := &database.User{
		Email:        fmt.Sprintf("middleware-%s@example.com", suffix),
		Username:     fmt.Sprintf("mw_%s", suffix),
		PasswordHash: "test-password-hash",
	}

	if err := db.Create(user).Error; err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	token := fmt.Sprintf("middleware-test-token-%s", suffix)

	session := database.Session{
		UserID:    user.ID,
		TokenHash: auth.HashSessionToken(token),
		ExpiresAt: expiresAt,
	}

	if err := db.Create(&session).Error; err != nil {
		t.Fatalf("failed to create test session: %v", err)
	}

	t.Cleanup(func() {
		db.Where("user_id = ?", user.ID).
			Delete(&database.Session{})

		db.Delete(&database.User{}, user.ID)
	})

	return user, token
}

/* Creates a session cookie with value: <token> */
func sessionCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:  sessionCookieName,
		Value: token,
	}
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := openMiddlewareTestDB(t)

	tests := []struct {
		name              string
		setup             func(t *testing.T, db *gorm.DB) (*http.Cookie, uint)
		wantStatus        int
		wantHandlerCalled bool
	}{
		{
			name: "no cookie",
			setup: func(t *testing.T, db *gorm.DB) (*http.Cookie, uint) {
				return nil, 0
			},
			wantStatus:        http.StatusUnauthorized,
			wantHandlerCalled: false,
		},
		{
			name: "empty cookie",
			setup: func(t *testing.T, db *gorm.DB) (*http.Cookie, uint) {
				return sessionCookie(""), 0
			},
			wantStatus:        http.StatusUnauthorized,
			wantHandlerCalled: false,
		},
		{
			name: "unknown token",
			setup: func(t *testing.T, db *gorm.DB) (*http.Cookie, uint) {
				return sessionCookie("unknown-session-token"), 0
			},
			wantStatus:        http.StatusUnauthorized,
			wantHandlerCalled: false,
		},
		{
			name: "expired session",
			setup: func(t *testing.T, db *gorm.DB) (*http.Cookie, uint) {
				_, token := createMiddlewareTestSession(
					t,
					db,
					time.Now().Add(-time.Hour),
				)

				return sessionCookie(token), 0
			},
			wantStatus:        http.StatusUnauthorized,
			wantHandlerCalled: false,
		},
		{
			name: "valid session",
			setup: func(t *testing.T, db *gorm.DB) (*http.Cookie, uint) {
				user, token := createMiddlewareTestSession(
					t,
					db,
					time.Now().Add(time.Hour),
				)

				return sessionCookie(token), user.ID
			},
			wantStatus:        http.StatusOK,
			wantHandlerCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			/* test setup */
			cookie, expectedUserID := tt.setup(t, db)

			handlerCalled := false
			var authenticatedUserID uint

			router := gin.New()

			router.GET(
				"/protected",
				AuthMiddleware(db),
				func(ctx *gin.Context) {
					handlerCalled = true

					user, exists := AuthenticatedUser(ctx)
					if !exists {
						ctx.Status(http.StatusInternalServerError)
						return
					}

					authenticatedUserID = user.ID
					ctx.Status(http.StatusOK)
				},
			)

			request := httptest.NewRequest(
				http.MethodGet,
				"/protected",
				nil,
			)

			if cookie != nil {
				request.AddCookie(cookie)
			}

			response := httptest.NewRecorder()

			/* imitate "send" request */
			router.ServeHTTP(response, request)

			/* check results */
			if response.Code != tt.wantStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.wantStatus,
					response.Code,
				)
			}

			if handlerCalled != tt.wantHandlerCalled {
				t.Errorf(
					"expected handler called to be %t, got %t",
					tt.wantHandlerCalled,
					handlerCalled,
				)
			}

			if expectedUserID != 0 && authenticatedUserID != expectedUserID {
				t.Errorf(
					"expected authenticated user ID %d, got %d",
					expectedUserID,
					authenticatedUserID,
				)
			}
		})
	}
}

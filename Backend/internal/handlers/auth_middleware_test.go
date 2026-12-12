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

// Opens the dedicated PostgreSQL test database and ensures
// that the required tables exist.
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
		t.Fatalf("failed to retrieve underlying database connection: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("failed to ping test database: %v", err)
	}

	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("failed to close test database connection: %v", err)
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

// Creates a test router with authentication middleware
// and a downstream handler.
func newAuthMiddlewareTestRouter(
	db *gorm.DB,
	next gin.HandlerFunc,
) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/protected",
		AuthMiddleware(db),
		next,
	)

	return router
}

// Creates a user and an associated session in the test database.
// Returns the user and the raw session token.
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

	// Register cleanup immediately after creating the user.
	t.Cleanup(func() {
		db.Where("user_id = ?", user.ID).
			Delete(&database.Session{})

		db.Delete(&database.User{}, user.ID)
	})

	token := fmt.Sprintf("middleware-test-token-%s", suffix)

	session := database.Session{
		UserID:    user.ID,
		TokenHash: auth.HashSessionToken(token),
		ExpiresAt: expiresAt,
	}

	if err := db.Create(&session).Error; err != nil {
		t.Fatalf("failed to create test session: %v", err)
	}

	return user, token
}

// Checks that a request receives HTTP 401 Unauthorized.
func assertUnauthorized(
	t *testing.T,
	router *gin.Engine,
	request *http.Request,
) {
	t.Helper()

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			response.Code,
		)
	}
}

func TestAuthMiddlewareNoCookie(t *testing.T) {
	handlerCalled := false

	router := newAuthMiddlewareTestRouter(
		nil,
		func(ctx *gin.Context) {
			handlerCalled = true
			ctx.Status(http.StatusOK)
		},
	)

	request := httptest.NewRequest(
		http.MethodGet,
		"/protected",
		nil,
	)

	assertUnauthorized(t, router, request)

	if handlerCalled {
		t.Error("protected handler should not have been called")
	}
}

func TestAuthMiddlewareEmptyCookie(t *testing.T) {
	handlerCalled := false

	router := newAuthMiddlewareTestRouter(
		nil,
		func(ctx *gin.Context) {
			handlerCalled = true
			ctx.Status(http.StatusOK)
		},
	)

	request := httptest.NewRequest(
		http.MethodGet,
		"/protected",
		nil,
	)

	request.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: "",
	})

	assertUnauthorized(t, router, request)

	if handlerCalled {
		t.Error("protected handler should not have been called")
	}
}

func TestAuthMiddlewareUnknownToken(t *testing.T) {
	db := openMiddlewareTestDB(t)

	handlerCalled := false

	router := newAuthMiddlewareTestRouter(
		db,
		func(ctx *gin.Context) {
			handlerCalled = true
			ctx.Status(http.StatusOK)
		},
	)

	request := httptest.NewRequest(
		http.MethodGet,
		"/protected",
		nil,
	)

	request.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: "unknown-session-token",
	})

	assertUnauthorized(t, router, request)

	if handlerCalled {
		t.Error("protected handler should not have been called")
	}
}

func TestAuthMiddlewareExpiredSession(t *testing.T) {
	db := openMiddlewareTestDB(t)

	_, token := createMiddlewareTestSession(
		t,
		db,
		time.Now().Add(-time.Hour),
	)

	handlerCalled := false

	router := newAuthMiddlewareTestRouter(
		db,
		func(ctx *gin.Context) {
			handlerCalled = true
			ctx.Status(http.StatusOK)
		},
	)

	request := httptest.NewRequest(
		http.MethodGet,
		"/protected",
		nil,
	)

	request.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: token,
	})

	assertUnauthorized(t, router, request)

	if handlerCalled {
		t.Error("protected handler should not have been called")
	}
}

func TestAuthMiddleware_ValidSession(t *testing.T) {
	db := openMiddlewareTestDB(t)

	user, token := createMiddlewareTestSession(
		t,
		db,
		time.Now().Add(time.Hour),
	)

	handlerCalled := false
	var authenticatedUserID uint

	router := newAuthMiddlewareTestRouter(
		db,
		func(ctx *gin.Context) {
			handlerCalled = true

			authenticatedUser, exists := AuthenticatedUser(ctx)
			if !exists {
				ctx.Status(http.StatusInternalServerError)
				return
			}

			authenticatedUserID = authenticatedUser.ID

			ctx.Status(http.StatusOK)
		},
	)

	request := httptest.NewRequest(
		http.MethodGet,
		"/protected",
		nil,
	)

	request.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: token,
	})

	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	if !handlerCalled {
		t.Error("protected handler should have been called")
	}

	if authenticatedUserID != user.ID {
		t.Errorf(
			"expected authenticated user ID %d, got %d",
			user.ID,
			authenticatedUserID,
		)
	}
}

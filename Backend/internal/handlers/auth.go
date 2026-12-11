package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"src/internal/auth"
	"src/internal/database"
)

const (
	msgInvalidCredentials = "email or password incorrect"
	sessionCookieName     = "__Host-session_token"
	sessionLifetime       = 1 * 24 * time.Hour
)

type AuthHandler struct {
	db *gorm.DB
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{
		db: db,
	}
}

/*
Request and response structures
*/

type registerRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type userResponse struct {
	ID        uint              `json:"id"`
	Email     string            `json:"email"`
	Username  string            `json:"username"`
	Role      database.UserRole `json:"role"`
	CreatedAt time.Time         `json:"created_at"`
}

var emailValidator = validator.New()

/*
Shared helpers
*/

func bindJSONRequest(ctx *gin.Context, dst any) bool {
	if err := ctx.ShouldBindJSON(dst); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return false
	}

	return true
}

func normalizeAndValidateEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if err := emailValidator.Var(email, "required,email"); err != nil {
		return "", err
	}

	return email, nil
}

func clearSessionCookie(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(
		sessionCookieName,
		"",
		-1,
		"/",
		"",
		true,
		true,
	)
}

/*
Login-specific helper

Returns the normalized identifier and whether it is an email address
*/

func normalizeLoginIdentifier(identifier string) (string, bool, error) {
	identifier = strings.TrimSpace(identifier)

	if identifier == "" {
		return "", false, errors.New("identifier cannot be empty")
	}

	if strings.ContainsRune(identifier, '@') {
		email, err := normalizeAndValidateEmail(identifier)
		if err != nil {
			return "", true, err
		}

		return email, true, nil
	}

	username := strings.ToLower(identifier)

	return username, false, nil
}

/*
HTTP handlers
*/

func (handler *AuthHandler) Register(ctx *gin.Context) {
	var request registerRequest
	if !bindJSONRequest(ctx, &request) {
		return
	}

	/* clear the request's password reference when the handler returns */
	defer func() {
		request.Password = ""
	}()

	email, err := normalizeAndValidateEmail(request.Email)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid email address",
		})
		return
	}

	if err := auth.ValidatePassword(request.Password); err != nil {
		errMsg := fmt.Sprintf(
			"password must contain between %d and %d characters",
			auth.MinPasswordLength,
			auth.MaxPasswordLength,
		)

		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": errMsg,
		})
		return
	}

	passwordHash, err := auth.HashPassword(request.Password)
	request.Password = "" // plaintext password not needed from this point on -> drop ASAP
	if err != nil {
		if errors.Is(err, auth.ErrPasswordTooLong) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "password is too long",
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to process password",
		})
		return
	}

	user := &database.User{
		Email:        email,
		PasswordHash: passwordHash,
	}

	err = handler.db.Transaction(func(tx *gorm.DB) error {
		if err := database.CreateUser(tx, user); err != nil {
			return err
		}

		if err := database.CreateSystemFriendship(tx, user); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		if errors.Is(err, database.ErrDuplicateEmail) {
			ctx.JSON(http.StatusConflict, gin.H{
				"error": "email address already registered",
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create account",
		})
		return
	}

	ctx.JSON(http.StatusCreated, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username, // FIXME: unpopulated at this point, random generate or leave empty and don't return here?
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	})
}

func (handler *AuthHandler) Login(ctx *gin.Context) {
	var request loginRequest

	if !bindJSONRequest(ctx, &request) {
		return
	}

	/* Clears the request's password reference when the handler returns */
	defer func() {
		request.Password = ""
	}()

	identifier, isEmail, err := normalizeLoginIdentifier(request.Identifier)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid email address or username",
		})
		return
	}

	// TODO: Username lookup will be added when username support is implemented
	if !isEmail {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": msgInvalidCredentials,
		})
		return
	}

	user, err := database.GetUserByEmail(handler.db, identifier)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": msgInvalidCredentials,
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve user",
		})
		return
	}

	passwordMatches, err := auth.VerifyPassword(
		request.Password,
		user.PasswordHash,
	)
	if err != nil {
		if errors.Is(err, auth.ErrPasswordTooLong) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": msgInvalidCredentials,
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to verify credentials",
		})
		return
	}

	if !passwordMatches {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": msgInvalidCredentials,
		})
		return
	}

	/* Generate session information */
	token := auth.GenerateSessionToken()
	tokenHash := auth.HashSessionToken(token)
	expiresAt := time.Now().UTC().Add(sessionLifetime)

	/* Store session information */
	session := &database.Session{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}

	/* Write session to database */
	if err := database.CreateSession(handler.db, session); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create session",
		})
		return
	}

	/* Set session cookie */
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(
		sessionCookieName,
		token,
		int(sessionLifetime.Seconds()),
		"/",
		"",
		true,
		true,
	)

	ctx.JSON(http.StatusOK, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	})
}

func (handler *AuthHandler) Logout(ctx *gin.Context) {
	token, err := ctx.Cookie(sessionCookieName)

	if err == nil {
		tokenHash := auth.HashSessionToken(token)

		if err := database.DeleteSessionByTokenHash(handler.db, tokenHash); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to log out",
			})
			return
		}
	} else if !errors.Is(err, http.ErrNoCookie) {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to read session cookie",
		})
		return
	}

	clearSessionCookie(ctx)

	ctx.Status(http.StatusNoContent)
}

func (handler *AuthHandler) Me(ctx *gin.Context) {
	user, exists := AuthenticatedUser(ctx)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "authentication required",
		})
		return
	}

	ctx.JSON(http.StatusOK, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	})
}

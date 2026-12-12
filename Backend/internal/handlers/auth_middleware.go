package handlers

import (
	"errors"
	"net/http"

	"src/internal/auth"
	"src/internal/database"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const authenticatedUserKey = "authenticatedUser"

func AuthMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, err := ctx.Cookie(sessionCookieName)
		if err != nil || token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			return
		}

		tokenHash := auth.HashSessionToken(token)

		session, err := database.GetActiveSessionByTokenHash(db, tokenHash)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			clearSessionCookie(ctx)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired session",
			})
			return
		}

		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "failed to verify session",
			})
			return
		}

		user, err := database.GetUserByID(db, session.UserID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			clearSessionCookie(ctx)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid session",
			})
			return
		}

		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "failed to retrieve user",
			})
			return
		}

		/* Make the authenticated user available to subsequent handlers */
		ctx.Set(authenticatedUserKey, user)

		/* Continue processing the request */
		ctx.Next()
	}
}

func AuthenticatedUser(ctx *gin.Context) (*database.User, bool) {
	/* Retrieve the authenticated user set during middleware authentication check */
	value, exists := ctx.Get(authenticatedUserKey)
	if !exists {
		return nil, false
	}

	/* Make sure the type matches the expected */
	user, ok := value.(*database.User)
	return user, ok
}

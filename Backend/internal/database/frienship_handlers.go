package database

import (
	"errors"
	"net/http"
	"src/internal/database"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	//"yourmodule/database" // TODO: replace "yourmodule" with the module name from your go.mod
)

// ---------- response shapes ----------
// We never return database directly, so fields like PasswordHash can't leak.

type userResponse struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
}

type friendRequestResponse struct {
	ID        uint         `json:"id"`
	User      userResponse `json:"user"` // the other person: requester for incoming, addressee for outgoing
	Status    string       `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
}

func toUserResponse(u database.User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email}
}

// ---------- helpers ----------

// currentUser returns the logged-in user's ID set by the auth middleware (FakeAuth for now).
// If there is none, it answers 401 and returns ok=false; the handler must then just return.
func currentUser(c *gin.Context) (uint, bool) {
	me := c.GetUint("userID")
	if me == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return 0, false
	}
	return me, true
}

// idParam reads a numeric URL parameter like :id. On failure it answers 400 and returns ok=false.
func idParam(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || v == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
		return 0, false
	}
	return uint(v), true
}

// respondError turns errors from database into HTTP status codes.
func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, database.ErrSelfRequest):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, database.ErrRequestNotFound),
		errors.Is(err, database.ErrUserNotFound),
		errors.Is(err, database.ErrNotFriends):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, database.ErrAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// ---------- friends ----------

// GET /friends
func ListFriendsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me, ok := currentUser(c)
		if !ok {
			return
		}
		friends, err := database.ListFriends(db, me)
		if err != nil {
			respondError(c, err)
			return
		}
		out := make([]userResponse, 0, len(friends))
		for _, f := range friends {
			out = append(out, toUserResponse(f))
		}
		c.JSON(http.StatusOK, out)
	}
}

// DELETE /friends/:userId
func RemoveFriendHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me, ok := currentUser(c)
		if !ok {
			return
		}
		other, ok := idParam(c, "userId")
		if !ok {
			return
		}
		if err := database.RemoveFriend(db, me, other); err != nil {
			respondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// ---------- friend requests ----------

type sendRequestBody struct {
	UserID uint `json:"user_id" binding:"required"`
}

// POST /friends/requests   body: {"user_id": 42}
func SendFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me, ok := currentUser(c)
		if !ok {
			return
		}
		var body sendRequestBody
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": `body must be {"user_id": <number>}`})
			return
		}
		f, err := database.SendFriendRequest(db, me, body.UserID)
		if err != nil {
			respondError(c, err)
			return
		}
		// Status is "pending", or "accepted" if the other user had already asked us.
		c.JSON(http.StatusCreated, gin.H{"id": f.ID, "status": f.Status})
	}
}

// GET /friends/requests/incoming
func ListIncomingHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me, ok := currentUser(c)
		if !ok {
			return
		}
		reqs, err := database.ListIncomingRequests(db, me)
		if err != nil {
			respondError(c, err)
			return
		}
		out := make([]friendRequestResponse, 0, len(reqs))
		for _, r := range reqs {
			out = append(out, friendRequestResponse{
				ID:        r.ID,
				User:      toUserResponse(r.Requester),
				Status:    r.Status,
				CreatedAt: r.CreatedAt,
			})
		}
		c.JSON(http.StatusOK, out)
	}
}

// GET /friends/requests/outgoing
func ListOutgoingHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me, ok := currentUser(c)
		if !ok {
			return
		}
		reqs, err := database.ListOutgoingRequests(db, me)
		if err != nil {
			respondError(c, err)
			return
		}
		out := make([]friendRequestResponse, 0, len(reqs))
		for _, r := range reqs {
			out = append(out, friendRequestResponse{
				ID:        r.ID,
				User:      toUserResponse(r.Addressee),
				Status:    r.Status,
				CreatedAt: r.CreatedAt,
			})
		}
		c.JSON(http.StatusOK, out)
	}
}

// POST /friends/requests/:id/accept
func AcceptFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return requestAction(db, database.AcceptFriendRequest)
}

// POST /friends/requests/:id/decline
func DeclineFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return requestAction(db, database.DeclineFriendRequest)
}

// DELETE /friends/requests/:id
func CancelFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return requestAction(db, database.CancelFriendRequest)
}

// requestAction is shared by accept, decline and cancel: they all take
// (db, requestID, me) and only differ in which database function they call.
func requestAction(db *gorm.DB, action func(*gorm.DB, uint, uint) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		me, ok := currentUser(c)
		if !ok {
			return
		}
		id, ok := idParam(c, "id")
		if !ok {
			return
		}
		if err := action(db, id, me); err != nil {
			respondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

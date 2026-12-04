package database

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// respondError picks the HTTP status code for an error from friendship.go.
func respondError(c *gin.Context, err error) {
	if errors.Is(err, ErrSelfRequest) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	} else if errors.Is(err, ErrRequestNotFound) || errors.Is(err, ErrUserNotFound) || errors.Is(err, ErrNotFriends) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	} else if errors.Is(err, ErrAlreadyExists) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// GET /friends
func ListFriendsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		friends, err := ListFriends(db, me)
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, friends)
	}
}

// DELETE /friends/:userId
func RemoveFriendHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		otherUserID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		err = RemoveFriend(db, me, uint(otherUserID))
		if err != nil {
			respondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// POST /friends/requests   body: {"user_id": 42}
func SendFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		var body struct {
			UserID uint `json:"user_id"`
		}
		if err := c.ShouldBindJSON(&body); err != nil || body.UserID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "body must be {\"user_id\": <number>}"})
			return
		}

		friendship, err := SendFriendRequest(db, me, body.UserID)
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, friendship)
	}
}

// GET /friends/requests/incoming
func ListIncomingHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		requests, err := ListIncomingRequests(db, me)
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, requests)
	}
}

// GET /friends/requests/outgoing
func ListOutgoingHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		requests, err := ListOutgoingRequests(db, me)
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, requests)
	}
}

// POST /friends/requests/:id/accept
func AcceptFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		requestID, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request id"})
			return
		}

		err = AcceptFriendRequest(db, uint(requestID), me)
		if err != nil {
			respondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// POST /friends/requests/:id/decline
func DeclineFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		requestID, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request id"})
			return
		}

		err = DeclineFriendRequest(db, uint(requestID), me)
		if err != nil {
			respondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// DELETE /friends/requests/:id
func CancelFriendRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")

		requestID, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request id"})
			return
		}

		err = CancelFriendRequest(db, uint(requestID), me)
		if err != nil {
			respondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

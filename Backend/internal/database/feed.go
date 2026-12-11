package database

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// The feed is not a table: it is a query over posts, limited to posts by me
// and my accepted friends, newest first.
//
// Paging uses a cursor instead of OFFSET. The cursor marks the last post of
// the previous page (its created_at and id), and the next page continues
// strictly after it. New posts arriving while someone scrolls therefore never
// shift items, so nothing is shown twice or skipped.

const (
	defaultFeedLimit = 20
	maxFeedLimit     = 50
)

var ErrInvalidCursor = errors.New("invalid cursor")

type FeedPage struct {
	Posts []Post `json:"posts"`
	// NextCursor is null when there are no more posts. Otherwise the client
	// passes it back as ?cursor=... to get the next page.
	NextCursor *string `json:"nextCursor"`
}

// Cursor format: "<created_at in unix microseconds>_<post id>". Postgres
// stores timestamps with microsecond precision, so this round-trips exactly.
func encodeFeedCursor(p Post) string {
	return fmt.Sprintf("%d_%d", p.CreatedAt.UnixMicro(), p.ID)
}

func decodeFeedCursor(s string) (time.Time, uint, error) {
	tsPart, idPart, ok := strings.Cut(s, "_")
	if !ok {
		return time.Time{}, 0, ErrInvalidCursor
	}
	micros, err := strconv.ParseInt(tsPart, 10, 64)
	if err != nil {
		return time.Time{}, 0, ErrInvalidCursor
	}
	id, err := strconv.ParseUint(idPart, 10, 64)
	if err != nil || id == 0 {
		return time.Time{}, 0, ErrInvalidCursor
	}
	return time.UnixMicro(micros), uint(id), nil
}

// Feed returns one page of posts by me and my friends, newest first.
// cursor is "" for the first page.
func Feed(db *gorm.DB, me uint, cursor string, limit int) (*FeedPage, error) {
	if limit <= 0 || limit > maxFeedLimit {
		limit = defaultFeedLimit
	}

	friendIDs, err := FriendIDs(db, me)
	if err != nil {
		return nil, err
	}
	authorIDs := append(friendIDs, me)

	q := db.Where("author_id IN ?", authorIDs)
	if cursor != "" {
		createdAt, id, err := decodeFeedCursor(cursor)
		if err != nil {
			return nil, err
		}
		// Row comparison: everything strictly older than the cursor post,
		// with id as tie-breaker for posts created in the same microsecond.
		q = q.Where("(created_at, id) < (?, ?)", createdAt, id)
	}

	// Fetch one extra row: if it exists, there is another page.
	posts := []Post{}
	err = q.Order("created_at DESC, id DESC").Limit(limit + 1).Find(&posts).Error
	if err != nil {
		return nil, err
	}

	page := &FeedPage{Posts: posts}
	if len(posts) > limit {
		page.Posts = posts[:limit]
		next := encodeFeedCursor(page.Posts[limit-1])
		page.NextCursor = &next
	}
	return page, nil
}

// GET /api/feed?limit=20&cursor=...
func FeedHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		me := c.GetUint("userID")
		if me == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
			return
		}
		limit, _ := strconv.Atoi(c.Query("limit"))
		page, err := Feed(db, me, c.Query("cursor"), limit)
		switch {
		case errors.Is(err, ErrInvalidCursor):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case err != nil:
			log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		default:
			c.JSON(http.StatusOK, page)
		}
	}
}

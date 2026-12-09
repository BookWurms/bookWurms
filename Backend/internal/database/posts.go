package database

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PostBook struct {
	Key              string   `json:"key" gorm:"not null;index"`
	Title            string   `json:"title" gorm:"not null"`
	Authors          []string `json:"author_name,omitempty" gorm:"serializer:json;type:jsonb"`
	FirstPublishYear int      `json:"first_publish_year,omitempty"`
	CoverID          int      `json:"cover_i,omitempty"`
}

// Post is a user's post about one book. The book is not stored in a table of
// our own: we keep the Open Library work key plus a snapshot of the details
// we display (title, authors, year, cover), so feeds render without calling
// Open Library for every post. The key lets the frontend link to the book or
// fetch more about it.
type Post struct {
	ID       uint `gorm:"primaryKey" json:"id"`
	AuthorID uint `gorm:"not null;index:idx_posts_author_created,priority:1" json:"authorId"`
	// Author exists only so AutoMigrate creates the foreign key. It is never
	// sent to clients, because User has no public name yet, only an email.
	Author    User      `gorm:"foreignKey:AuthorID;constraint:OnDelete:CASCADE" json:"-"`
	Book      PostBook  `gorm:"embedded;embeddedPrefix:book_" json:"book"`
	Body      string    `gorm:"type:text;not null" json:"body"`
	CreatedAt time.Time `gorm:"index:idx_posts_author_created,priority:2,sort:desc" json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func MigratePosts(db *gorm.DB) error {
	return db.AutoMigrate(&Post{})
}

const maxPostBodyLen = 5000 // characters, not bytes

var (
	ErrPostNotFound  = errors.New("post not found")
	ErrNotPostAuthor = errors.New("only the author can change this post")
	ErrInvalidPost   = errors.New("invalid post")
)

// Open Library work keys look like "/works/OL45804W".
var workKeyRe = regexp.MustCompile(`^/works/OL[0-9]+W$`)

func validatePostInput(book PostBook, body string) (PostBook, string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return book, body, fmt.Errorf("%w: body must not be empty", ErrInvalidPost)
	}
	if utf8.RuneCountInString(body) > maxPostBodyLen {
		return book, body, fmt.Errorf("%w: body is longer than %d characters", ErrInvalidPost, maxPostBodyLen)
	}
	book.Key = strings.TrimSpace(book.Key)
	book.Title = strings.TrimSpace(book.Title)
	if !workKeyRe.MatchString(book.Key) {
		return book, body, fmt.Errorf(`%w: book.key must look like "/works/OL45804W"`, ErrInvalidPost)
	}
	if book.Title == "" {
		return book, body, fmt.Errorf("%w: book.title must not be empty", ErrInvalidPost)
	}
	return book, body, nil
}

// CreatePost stores a new post by authorID about book.
func CreatePost(db *gorm.DB, authorID uint, book PostBook, body string) (*Post, error) {
	book, body, err := validatePostInput(book, body)
	if err != nil {
		return nil, err
	}
	p := Post{AuthorID: authorID, Book: book, Body: body}
	if err := db.Omit("Author").Create(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// GetPost loads a post without any permission check; use GetVisiblePost in
// handlers.
func GetPost(db *gorm.DB, id uint) (*Post, error) {
	var p Post
	err := db.First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPostNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CanViewPost: you see your own posts and your friends' posts.
func CanViewPost(db *gorm.DB, me uint, p *Post) (bool, error) {
	if p.AuthorID == me {
		return true, nil
	}
	return AreFriends(db, me, p.AuthorID)
}

// GetVisiblePost returns the post if me may see it. A post that exists but is
// not visible also returns ErrPostNotFound, so its existence does not leak.
// Comments will use this too: "you can comment if you can see the post".
func GetVisiblePost(db *gorm.DB, me, id uint) (*Post, error) {
	p, err := GetPost(db, id)
	if err != nil {
		return nil, err
	}
	ok, err := CanViewPost(db, me, p)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrPostNotFound
	}
	return p, nil
}

// UpdatePostBody changes the text of a post. The book stays fixed.
func UpdatePostBody(db *gorm.DB, me, id uint, body string) (*Post, error) {
	p, err := GetVisiblePost(db, me, id)
	if err != nil {
		return nil, err
	}
	if p.AuthorID != me {
		return nil, ErrNotPostAuthor
	}
	_, body, err = validatePostInput(p.Book, body)
	if err != nil {
		return nil, err
	}
	p.Body = body
	if err := db.Model(p).Update("body", body).Error; err != nil {
		return nil, err
	}
	return p, nil
}

// DeletePost removes a post; only its author may do so.
func DeletePost(db *gorm.DB, me, id uint) error {
	p, err := GetVisiblePost(db, me, id)
	if err != nil {
		return err
	}
	if p.AuthorID != me {
		return ErrNotPostAuthor
	}
	return db.Delete(p).Error
}

// ListPostsByUser returns userID's newest posts (for a profile page), if me is
// that user or one of their friends.
func ListPostsByUser(db *gorm.DB, me, userID uint, limit int) ([]Post, error) {
	if me != userID {
		ok, err := AreFriends(db, me, userID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrPostNotFound
		}
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	posts := []Post{}
	err := db.Where("author_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&posts).Error
	return posts, err
}

// ---- handlers ----

// Request bodies are validated by validatePostInput, not by binding tags, so
// clients get readable error messages.

type createPostRequest struct {
	Book PostBook `json:"book"`
	Body string   `json:"body"`
}

type updatePostRequest struct {
	Body string `json:"body"`
}

func postIDParam(c *gin.Context, name string) (uint, bool) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
		return 0, false
	}
	return uint(n), true
}

func writePostError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidPost):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrPostNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": ErrPostNotFound.Error()})
	case errors.Is(err, ErrNotPostAuthor):
		c.JSON(http.StatusForbidden, gin.H{"error": ErrNotPostAuthor.Error()})
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

// POST /api/posts  {"book": {...Open Library search result...}, "body": "..."}
func CreatePostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createPostRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		p, err := CreatePost(db, c.GetUint("userID"), req.Book, req.Body)
		if err != nil {
			writePostError(c, err)
			return
		}
		c.JSON(http.StatusCreated, p)
	}
}

// GET /api/posts/:id
func GetPostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := postIDParam(c, "id")
		if !ok {
			return
		}
		p, err := GetVisiblePost(db, c.GetUint("userID"), id)
		if err != nil {
			writePostError(c, err)
			return
		}
		c.JSON(http.StatusOK, p)
	}
}

// PATCH /api/posts/:id  {"body": "..."}
func UpdatePostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := postIDParam(c, "id")
		if !ok {
			return
		}
		var req updatePostRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		p, err := UpdatePostBody(db, c.GetUint("userID"), id, req.Body)
		if err != nil {
			writePostError(c, err)
			return
		}
		c.JSON(http.StatusOK, p)
	}
}

// DELETE /api/posts/:id
func DeletePostHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := postIDParam(c, "id")
		if !ok {
			return
		}
		if err := DeletePost(db, c.GetUint("userID"), id); err != nil {
			writePostError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// GET /api/users/:id/posts?limit=20
func ListUserPostsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := postIDParam(c, "id")
		if !ok {
			return
		}
		limit, _ := strconv.Atoi(c.Query("limit"))
		posts, err := ListPostsByUser(db, c.GetUint("userID"), userID, limit)
		if err != nil {
			writePostError(c, err)
			return
		}
		c.JSON(http.StatusOK, posts)
	}
}

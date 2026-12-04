package handlers

import (
	"log"
	"src/internal/database"

	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// used by docker health check, returns a simple 200 status ok response
func GetOk(ctx *gin.Context) {
	ctx.JSON(200, gin.H{"status": "ok"})
}

type BookHandler struct {
	db *gorm.DB
}

func NewBookHandler(db *gorm.DB) *BookHandler {
	return &BookHandler{db: db}
}

// SearchBooksTitleAuthorIsbn returns up to 20 books matching q in title, author or ISBN.
//
//	@Summary	Search books
//	@Param		q	query		string	false	"search text (2-200 bytes)"
//	@Success	200	{array}		database.Book
//	@Failure	400	{object}	map[string]string
//	@Failure	500	{object}	map[string]string
//	@Router		/api/books/combined-search [get]
func (bookHandler *BookHandler) SearchBooksTitleAuthorIsbn(ctx *gin.Context) {
	queryDB := bookHandler.db.Order("id").Limit(20)

	if rawSearch := ctx.Query("q"); rawSearch != "" {
		search, err := normalizeSearchQuery(rawSearch)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		pattern := "%" + search + "%"
		queryDB = queryDB.Where("(title ILIKE ? OR author ILIKE ? OR isbn ILIKE ?)", pattern, pattern, pattern)
	}
	var books []database.Book
	err := queryDB.Find(&books).Error
	if err != nil {
		log.Printf("error retrieving books: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve books"})
		return
	}

	ctx.JSON(http.StatusOK, books)
}

package handlers

import (
	"context"
	"log"
	"net/http"

	"src/internal/openlibrary"

	"github.com/gin-gonic/gin"
)

type ExternalBookHandler struct {
	bookService ExternalBookService
}

func NewExternalBookHandler(bookService ExternalBookService) *ExternalBookHandler {
	return &ExternalBookHandler{bookService: bookService}
}

type ExternalBookService interface {
	Search(ctx context.Context, query string) ([]openlibrary.Book, error)
	// Cover(ctx context.Context, coverId string) ([]openlibrary.TODO, error)
}

func (handler *ExternalBookHandler) SearchBooks(ctx *gin.Context) {
	search, err := normalizeSearchQuery(ctx.Query("q"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	books, err := handler.bookService.Search(ctx.Request.Context(), search)
	if err != nil {
		log.Printf("external book search for %q failed: %v", search, err)
		ctx.JSON(http.StatusBadGateway, gin.H{"error": "external search failed"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"books": books})
}

// TODO: work in progress, maybe not needed
func (handler *ExternalBookHandler) GetCover(ctx *gin.Context) {
	coverId := ctx.Param("id")
	if coverId == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cover ID is required"})
		return
	}

	// cover, err := handler.bookService.Cover(ctx.Request.Context(), coverId)
	// if err != nil {
	// 	ctx.JSON(http.StatusBadGateway, gin.H{"error": "cover ID fetch failed"})
	// 	return
	// }

	// ctx.JSON(http.StatusOK, gin.H{"Cover": cover})
}

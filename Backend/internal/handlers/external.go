package handlers

import (
	"context"
	"log"
	"net/http"
	"strings"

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
}

func (handler *ExternalBookHandler) SearchBooks(ctx *gin.Context) {
	query := strings.TrimSpace(ctx.Query("q"))
	if len(query) < 2 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "query too short"})
		return
	} else if len(query) > 200 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "query too long"})
		return
	}

	books, err := handler.bookService.Search(ctx.Request.Context(), query)
	if err != nil {
		log.Printf("external book search for %q failed: %v", query, err)
		ctx.JSON(http.StatusBadGateway, gin.H{"error": "external search failed"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"books": books})
}

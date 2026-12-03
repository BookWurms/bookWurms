package handlers

import (
	"archive/zip"
	"io/fs"
	"log"
	"src/internal/database"
	"strings"

	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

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

// GetBooks returns up to 20 books, ordered by id.
// q searches title, author and ISBN (partial, case-insensitive).
// author filters by exact author name and is ignored when q is set.
//
//	@Summary	List or search books
//	@Param		q		query	string	false	"search in title, author and ISBN (2-200 bytes)"
//	@Param		author	query	string	false	"exact author name, ignored when q is set"
//	@Success	200		{array}		database.Book
//	@Failure	400		{object}	ErrorResponse
//	@Failure	500		{object}	ErrorResponse
//	@Router		/books [get]
func (bookHandler *BookHandler) GetBooks(ctx *gin.Context) {
	queryDB := bookHandler.db.Order("id").Limit(20)

	author := strings.TrimSpace(ctx.Query("author"))

	if rawSearch := ctx.Query("q"); rawSearch != "" {
		search, err := normalizeSearchQuery(rawSearch)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, ErrorResponse{err.Error()})
			return
		}
		pattern := "%" + search + "%"
		queryDB = queryDB.Where("(title ILIKE ? OR author ILIKE ? OR isbn ILIKE ?)", pattern, pattern, pattern)
	} else if author != "" {
		queryDB = queryDB.Where("author = ?", author)
	}

	var books []database.Book
	err := queryDB.Find(&books).Error
	if err != nil {
		log.Printf("error retrieving books: %v", err)
		ctx.JSON(http.StatusInternalServerError, ErrorResponse{"could not retrieve books"})
		return
	}

	ctx.JSON(http.StatusOK, books)
}

/*
Migrated from main, this will take the file, and join it into the uploads folder.
Needs to validate the file is in fact an epub in the backend.
*/
func (bookHandler *BookHandler) UploadBook(ctx *gin.Context) {
	file, err := ctx.FormFile("ebook")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{err.Error()})
		return
	}
	log.Println(file.Filename)

	if filepath.Ext(file.Filename) != ".epub" {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{"file is not .epub"})
		return
	}

	dst := filepath.Join("/books", filepath.Base(file.Filename))

	upload, err := file.Open()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{"File could not be read"})
		return
	}
	defer upload.Close()

	//check if its actually a compressed zip file
	// without this, a file renamed as .epub would cause gin to panic.
	readZip, err := zip.NewReader(upload, file.Size)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{".epub file is invalid"})
		return
	}

	//ok so now we can take the first file, which in an epub should always be mimetype, and the
	//exact byte size should be 20. if this isnt true, we send a bad request. Only then, do
	// we actually attempt saving and seeding.
	// https://www.edrlab.org/open-standards/anatomy-of-an-epub-3-file/
	// This is still vulnerable, but for our use-case, we can either leave this as is, or go further.
	firstLine := readZip.File[0]
	if firstLine.Name == "mimetype" && firstLine.UncompressedSize64 == 20 {
		fmt.Printf("Filename: %s || Size: %d \n", readZip.File[0].Name, firstLine.UncompressedSize64)

	} else {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{".epub file is invalid"})
		return
	}

	ctx.SaveUploadedFile(file, dst) //physically save this to the /books after all parsing is done.
	database.SeedBook(bookHandler.db, dst)
	//debug print
	ctx.String(http.StatusOK, fmt.Sprintf("'%s' uploaded successfully", file.Filename))
}

// handler for getting the cover by ID. requires zipreader since epubs are compressed.
func (bookHandler *BookHandler) GetCover(ctx *gin.Context) {
	var book database.Book
	if err := bookHandler.db.First(&book, ctx.Param("id")).Error; err != nil {
		ctx.JSON(http.StatusNotFound, ErrorResponse{"Book not found"})
		return
	}
	epub, err := zip.OpenReader(filepath.Join("/books", book.Ebook))
	if err != nil {
		ctx.JSON(http.StatusNotFound, ErrorResponse{"Cannot Open Ebook"})
		return
	}
	defer epub.Close()
	image, err := fs.ReadFile(epub, *book.Cover)
	if err != nil {
		ctx.JSON(http.StatusNotFound, ErrorResponse{"Cover cannot be read (possibly this book has different naming convention)"})
		return
	}
	ctx.Data(http.StatusOK, "image/jpeg", image)
}

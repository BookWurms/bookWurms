package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"src/internal/database"
	"src/internal/handlers"
	"src/internal/maintenance"
	"src/internal/openlibrary"
)

const miB = 1 << 20
const maxMemory = 8 * miB

func runServer(addr string, handler http.Handler) error {
	srv := &http.Server{
		Addr:    addr,
		Handler: handler,
	}
	return srv.ListenAndServe()
}

func main() {
	gormDB, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	if err := database.MigrateUsers(gormDB); err != nil {
		log.Fatal(err)
	}

	if err := database.MigrateSessions(gormDB); err != nil {
		log.Fatal(err)
	}

	if err := database.CreateSeededBookTable(gormDB); err != nil {
		log.Fatal(err)
	}

	if err := database.SeedAllBooks(gormDB, "/books"); err != nil {
		log.Fatal(err)
	}

	/*
	 initialize gin server context and register handlers
	*/
	router := gin.Default()
	router.MaxMultipartMemory = maxMemory

	authHandler := handlers.NewAuthHandler(gormDB)
	externalHandler := handlers.NewExternalBookHandler(openlibrary.NewClient())

	/* API routes */
	apiRoutes := router.Group("/api")
	apiRoutes.GET("/health", database.GetOk) // docker health check

	/* Authentication routes */
	authRoutes := apiRoutes.Group("/auth")
	authRoutes.POST("/register", authHandler.Register)
	authRoutes.POST("/login", authHandler.Login)
	authRoutes.POST("/logout", authHandler.Logout)

	/* Book routes */
	bookRoutes := apiRoutes.Group("/books")
	bookRoutes.GET("", database.GetBooks(gormDB))
	bookRoutes.POST("", database.UploadBook(gormDB))
	bookRoutes.GET("/searchableFields", database.GetFieldsTagedSearchable()) //dropdown list, searchable books
	bookRoutes.GET("/search", database.SearchBooklistInAnyField(gormDB))     //match chosen text field
	bookRoutes.GET("/:id/cover", database.GetCover(gormDB))                  //get the cover corresponding to the ID.
	bookRoutes.GET("/external", externalHandler.SearchBooks)                 // Open Library, not saved

	/* Initialization of periodic cleanup of expired login sessions from the database */
	go maintenance.RunSessionCleanup(gormDB, 10*time.Minute)

	if err := runServer(":50000", router); err != nil {
		log.Fatal(err)
	}
}

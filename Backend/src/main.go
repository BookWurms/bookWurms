package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"src/internal/database"
	"src/internal/handlers"
	"src/internal/openlibrary"
)

const miB = 1 << 20
const maxMemory = 8 * miB

func runServer(addr string, handler http.Handler) error {
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
	}
	return server.ListenAndServe()
}

func main() {
	// complete setup of the database
	db, err := database.Setup()
	if err != nil {
		log.Fatal(err)
	}

	// raw for closing the db
	rawSqlDb, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer rawSqlDb.Close()

	/*
	 initialize gin server context and register handlers
	*/
	router := gin.Default()
	router.MaxMultipartMemory = maxMemory

	authHandler := handlers.NewAuthHandler(db)
	bookHandler := handlers.NewBookHandler(db)
	externalHandler := handlers.NewExternalBookHandler(openlibrary.NewClient())

	apiRoutes := router.Group("/api")
	apiRoutes.
		GET("/health", handlers.GetOk) // docker health check

	apiRoutes.Group("/auth").
		POST("/register", authHandler.Register).
		POST("/login", authHandler.Login)

	apiRoutes.Group("/books").
		GET("", bookHandler.GetBooks).
		POST("", bookHandler.UploadBook).
		GET("/:id/cover", bookHandler.GetCover).
		GET("/external", externalHandler.SearchBooks)

	if err := runServer(":50000", router); err != nil {
		log.Fatal(err)
	}
}

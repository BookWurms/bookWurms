package main

import (
	"log"
	"net/http"
	"strconv"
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

	if err := database.MigrateAllTables(gormDB); err != nil {
		log.Fatal(err)
	}

	if err := database.SeedAllBooks(gormDB, "/books"); err != nil {
		log.Fatal(err)
	}

	if err := database.MigrateFriendships(gormDB); err != nil {
		log.Fatal(err)
	} // FIXME: maybe move into MigrateAllTables() ?

	if err := database.CreateSystemUser(gormDB); err != nil {
		log.Fatal(err)
	} // FIXME: maybe move into MigrateAllTables() ?

	/*
	 initialize gin server context and register handlers
	*/
	router := gin.Default()
	router.MaxMultipartMemory = maxMemory

	authHandler := handlers.NewAuthHandler(gormDB)
	externalHandler := handlers.NewExternalBookHandler(openlibrary.NewClient())
	bookHandler := handlers.NewBookHandler(gormDB)

	/* API routes */
	apiRoutes := router.Group("/api")
	apiRoutes.GET("/health", handlers.GetOk) // docker health check

	/* Authentication routes */
	authRoutes := apiRoutes.Group("/auth")
	authRoutes.POST("/register", authHandler.Register)
	authRoutes.POST("/login", authHandler.Login)
	authRoutes.POST("/logout", authHandler.Logout)
	/* protected identity check */
	authRoutes.GET("/me", handlers.AuthMiddleware(gormDB), authHandler.Me)

	/* Book routes */
	bookRoutes := apiRoutes.Group("/books")
	bookRoutes.GET("", database.GetBooks(gormDB))

	// bookRoutes.POST("", handlers.AuthMiddleware(gormDB), database.UploadBook(gormDB)) // middleware-protected upload
	bookRoutes.POST("", database.UploadBook(gormDB))                                 // FIXME: replace with protected version when tested
	bookRoutes.GET("/searchableFields", database.GetFieldsTagedSearchable())         //dropdown list, searchable books
	bookRoutes.GET("/search", database.SearchBooklistInAnyField(gormDB))             //match chosen text field
	bookRoutes.GET("/searchInAllFields", database.SearchBooklistInAllFields(gormDB)) //Serch in ALL fields for the text
	bookRoutes.GET("/:id/cover", database.GetCover(gormDB))                          //get the cover corresponding to the ID.
	bookRoutes.GET("/external", externalHandler.SearchBooks)                         // Open Library, not saved
	bookRoutes.GET("/:id/file", database.GetEpubFile(gormDB))
	bookRoutes.GET("/combined-search", bookHandler.SearchBooksTitleAuthorIsbn)

	/* Initialization of periodic cleanup of expired login sessions from the database */
	go maintenance.RunSessionCleanup(gormDB, 10*time.Minute)

	//friendRoutes := apiRoutes.Group("/friends") // TODO: delete?
	/*
		TODO: test first and modify friend handler functions if needed
		info retrieved from gin context differs:
		currently getting userID as uint, but middleware stores the whole user struct containing the field "ID"
	*/
	// friends := apiRoutes.Group("/friends", handlers.AuthMiddleware(gormDB))
	friends := apiRoutes.Group("/friends", FakeAuth()) // TODO: replace with real auth middleware
	{
		friends.GET("", database.ListFriendsHandler(gormDB))
		friends.DELETE("/:userId", database.RemoveFriendHandler(gormDB))
		friends.POST("/requests", database.SendFriendRequestHandler(gormDB))
		friends.GET("/requests/incoming", database.ListIncomingHandler(gormDB))
		friends.GET("/requests/outgoing", database.ListOutgoingHandler(gormDB))
		friends.POST("/requests/:id/accept", database.AcceptFriendRequestHandler(gormDB))
		friends.POST("/requests/:id/decline", database.DeclineFriendRequestHandler(gormDB))
		friends.DELETE("/requests/:id", database.CancelFriendRequestHandler(gormDB))
	}

	/* WebSocket routes */
	websocketRoutes := apiRoutes.Group("/websocket")
	websocketRoutes.GET("/upgrade", handlers.Upgrade)

	if err := runServer(":50000", router); err != nil {
		log.Fatal(err)
	}
}

// DEV ONLY: pretend to be whatever user the X-User-ID header says. Delete once real auth exists.
func FakeAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, err := strconv.ParseUint(c.GetHeader("X-User-ID"), 10, 64); err == nil {
			c.Set("userID", uint(id))
		}
		c.Next()
	}
}

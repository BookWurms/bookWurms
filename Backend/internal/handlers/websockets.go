package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow all connections by default
		return true
	},
}

// type WebSocketHandler struct {
// 	webSocket *WebSocket
// }

// func NewWebSocketHandler(webSocket *WebSocket) *WebSocketHandler {
// 	return &WebSocketHandler{webSocket: webSocket}
// }

// upgrade HTTP to WebSocket
// func (handler *WebSocketHandler) Upgrade(ctx *gin.Context) {
func Upgrade(ctx *gin.Context) {

	connection, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		// ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upgrade to WebSocket"})
		return
	}
	defer connection.Close()
	for {
		connection.WriteJSON(gin.H{"type": "test", "data": "1"})
		time.Sleep(1 * time.Second)
		// var _, _, err = connection.ReadMessage()
		// if err != nil {
		// 	log.Printf("Error reading message: %v", err)
		// 	break
		// }
		// connection.WriteJSON(gin.H{"test": "2"})
	}

}

// curl -i -N -k --http1.1 -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" https://localhost:8444/api/websocket/upgrade

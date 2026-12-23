package handlers

import (
	"encoding/json"
	"log"
	"net/http"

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

type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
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
		log.Printf("Error, Failed to upgrade WebSocket: %v", err)
		// ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upgrade to WebSocket"})
		return
	}

	defer connection.Close()
	for {
		var msg Message
		if err := connection.ReadJSON(&msg); err != nil {
			log.Printf("Error reading message: %v", err)
			return
		}

		switch msg.Type {
		case "echo":
			err := connection.WriteJSON(msg)
			if err != nil {
				log.Printf("Error writing message: %v", err)
				return
			}
		default:
			log.Printf("Unknown message type: %q", msg.Type)
		}
	}
}

// curl -i -N -k --http1.1 -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" https://localhost:8444/api/websocket/upgrade

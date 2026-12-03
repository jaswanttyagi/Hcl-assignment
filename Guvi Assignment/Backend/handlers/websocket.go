package handlers

import (
	"log"
	"net/http"
	"sync"
	"context"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"guvi-backend/database"
)


var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        origin := r.Header.Get("Origin")

        allowedOrigins := map[string]bool{
            "http://localhost:3000": true,
            "https://hcl-assignment-frontend-ejxv.vercel.app": true,
            "https://hcl-assignment-frontend-5d9w.vercel.app": true,
        }

        return allowedOrigins[origin]
    },
}

var pollHub = Hub{
	clients: make(map[*websocket.Conn]bool),
}

type Hub struct {
	clients map[*websocket.Conn]bool
	mutex   sync.Mutex
}

// quick helper to dump state if needed later
func (h *Hub) clientCount() int {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return len(h.clients)
}

func (h *Hub) broadcast(msg []byte) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	for client := range h.clients {
		err := client.WriteMessage(websocket.TextMessage, msg)

		if err != nil {
			log.Println("write err:", err)
			client.Close()
			delete(h.clients, client)
		}
	}
}

func (h *Hub) registerClient(c *websocket.Conn) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.clients[c] = true
	log.Println("client joined")
}

func (h *Hub) unregisterClient(conn *websocket.Conn) {
	h.mutex.Lock()
	delete(h.clients, conn)
	conn.Close()
	h.mutex.Unlock()
	log.Println("client left")
}

func PollWebSocket(c *gin.Context) {
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("upgrade fail: ", err)
		return
	}

	pollHub.registerClient(ws)
	defer pollHub.unregisterClient(ws)

	for {
		_, _, err := ws.ReadMessage()
		if err != nil {
			// read loop died, clean up handled by defer
			break
		}
	}
}

func BroadcastMessage(msg []byte){
	pollHub.broadcast(msg)
}

func StartRedisSubscriber() {
	pubsub := database.RedisClient.Subscribe(context.Background(), "poll_updates")

	defer pubsub.Close()

	log.Println("Reddis subsriber start")

	for msg := range pubsub.Channel() {
		log.Println("Redis message received")
        BroadcastMessage([]byte(msg.Payload))
	}
}

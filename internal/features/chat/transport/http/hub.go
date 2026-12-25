package chat_transport_http

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

const clientQueueSize = 32

type socketClient struct {
	userID int
	conn   *websocket.Conn
	send   chan []byte
	done   chan struct{}
	once   sync.Once
}

func (c *socketClient) stop() {
	c.once.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

type chatHub struct {
	mu      sync.RWMutex
	clients map[int]map[*socketClient]struct{}
}

func newChatHub() *chatHub {
	return &chatHub{clients: make(map[int]map[*socketClient]struct{})}
}

func (h *chatHub) register(userID int, conn *websocket.Conn) *socketClient {
	client := &socketClient{
		userID: userID,
		conn:   conn,
		send:   make(chan []byte, clientQueueSize),
		done:   make(chan struct{}),
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*socketClient]struct{})
	}
	h.clients[userID][client] = struct{}{}
	return client
}

func (h *chatHub) unregister(client *socketClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if clients := h.clients[client.userID]; clients != nil {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.clients, client.userID)
		}
	}
	client.stop()
}

func (h *chatHub) broadcast(userID int, event any) {
	message, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.clients[userID] {
		select {
		case client.send <- message:
		default:
			client.stop()
		}
	}
}

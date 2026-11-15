package socket

import (
	"slices"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

/*
- a map of rooms
- each key is a room name
- each room is a slice of websocket connections
*/
type roomsMap map[string][]*websocket.Conn

var (
	rooms roomsMap = make(roomsMap)
	mu    sync.RWMutex
)

func Join(room string, socket *websocket.Conn) {
	mu.Lock()
	defer mu.Unlock()

	// see if room already exists
	if _, ok := rooms[room]; !ok {
		rooms[room] = []*websocket.Conn{}
	}

	socketsInRoom := rooms[room]
	socketsInRoom = append(socketsInRoom, socket)
	rooms[room] = socketsInRoom
}

func Leave(room string, socket *websocket.Conn) {
	mu.Lock()
	defer mu.Unlock()

	for i, v := range rooms[room] {
		if v == socket {

			updatedRoom := slices.Delete(rooms[room], i, i+1)

			// remove room from map if nobody in there anymore
			if len(updatedRoom) == 0 {
				delete(rooms, room)
			} else {
				rooms[room] = updatedRoom
			}
			break
		}
	}
}

func SendMessage(room string, messageType int, message []byte, socket *websocket.Conn) {
	mu.RLock()
	defer mu.RUnlock()

	for _, conn := range rooms[room] {
		// dont send to initial sender
		if conn == socket {
			continue
		}

		if err := conn.WriteMessage(messageType, message); err != nil {
			logrus.Error(err) // log error and continue
		}
	}
}

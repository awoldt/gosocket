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

each user in room needs to be a pointer to a struct that has its own write mutex
gorilla websocket only allows one concurrent write at a time, someone getting many
messages at once could crash
*/
type userInRoom struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

type roomsMap map[string][]*userInRoom

var (
	rooms roomsMap     = make(roomsMap)
	mu    sync.RWMutex // project level mutex on rooms map
)

func Join(room string, socket *websocket.Conn) {
	mu.Lock()
	defer mu.Unlock()

	// see if room already exists
	if _, ok := rooms[room]; !ok {
		rooms[room] = []*userInRoom{}
	}

	socketsInRoom := rooms[room]
	socketsInRoom = append(socketsInRoom, &userInRoom{
		conn: socket,
	})
	rooms[room] = socketsInRoom
}

func Leave(room string, socket *websocket.Conn) {
	mu.Lock()
	defer mu.Unlock()

	for i, user := range rooms[room] {
		if user.conn == socket {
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
	users := rooms[room]
	mu.RUnlock() // no need for read once users in room is copied

	for _, user := range users {
		// dont send to initial sender
		if user.conn == socket {
			continue
		}

		user.mu.Lock()
		err := user.conn.WriteMessage(messageType, message)
		user.mu.Unlock()

		if err != nil {
			logrus.Error(err) // log error and continue
			return
		}
	}
}

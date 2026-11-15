package cli

import (
	"context"
	"fmt"
	"net/http"

	"github.com/awoldt/gosocket/socket"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v3"
)

func StartServer(ctx context.Context, c *cli.Command) error {
	flags := GetFlagConfig(c)

	var shouldLog = false
	if flags.Log {
		shouldLog = true
	}

	logrus.Infof("websocket server listening on :%v", flags.Port) // always log server starting

	var upgrader = websocket.Upgrader{}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			logrus.Error(err)
			return
		}

		defer conn.Close()

		// join room
		roomName := r.URL.Path
		socket.Join(roomName, conn)
		logInfo(shouldLog, "someone joined room "+roomName)

		for {
			messageType, p, err := conn.ReadMessage()
			if err != nil {
				// leave room
				socket.Leave(roomName, conn)
				logInfo(shouldLog, "someone left room "+roomName)
				return
			}

			// send message
			socket.SendMessage(roomName, messageType, p, conn)
		}
	})

	logrus.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", flags.Port), nil))
	return nil
}

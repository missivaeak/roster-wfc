// Package socket handles the websocket connection to the client
package socket

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: checkOrigin,
}

func MakeHandler(
	handleMessage func([]byte) []byte,
	handleConnect func() ([][]byte, error),
) http.HandlerFunc {
	return func(writer http.ResponseWriter, req *http.Request) {
		conn, err := upgrader.Upgrade(writer, req, nil)
		if err != nil {
			fmt.Println("Error upgrading connection:", err)
			return
		}

		defer func() {
			if err := conn.Close(); err != nil {
				fmt.Println("Connection closed:", err)
			}
		}()

		initialHydrations, err := handleConnect()
		if err != nil {
			fmt.Println("Error creating intitial hydration:", err)
			return
		}
		for _, hydration := range initialHydrations {
			if err := conn.WriteMessage(websocket.TextMessage, hydration); err != nil {
				fmt.Println("Error sending initial hydration:", err)
				return
			}
		}

		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				fmt.Println("Error receiving message:", err)
				return
			}

			reply := handleMessage(message)

			if err := conn.WriteMessage(websocket.TextMessage, reply); err != nil {
				fmt.Println("Error sending message:", err)
				return
			}
		}
	}
}

package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/missivaeak/roster-wfc/backend/handlers"
)

var upgrader = websocket.Upgrader{}

func handleWebSocket(writer http.ResponseWriter, req *http.Request) {
	conn, err := upgrader.Upgrade(writer, req, nil)
	if err != nil {
		log.Println(err)
		return
	}

	defer func() {
		if err := conn.Close(); err != nil {
			log.Println(err)
		}
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println(err)
			return
		}

		fmt.Println("Received message:", string(message))
		reply, err := handlers.Handle(message)
		if err != nil {
			fmt.Println("Error in handler: ", err)
			return
		}

		if err := conn.WriteMessage(1, reply); err != nil {
			return
		}
	}
}

func main() {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("./static")))
	mux.HandleFunc("/ws", handleWebSocket)

	log.Println("Listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

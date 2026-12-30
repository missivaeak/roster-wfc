package main

import (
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
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			log.Println(err)
			return
		}

		log.Println("Received message: ", messageType)
		log.Println("Received message:", string(message))
		messageDown, err := handlers.Handle(message)
		if err != nil {
			log.Println(err)
			return
		}

		if err := conn.WriteMessage(messageType, messageDown); err != nil {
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

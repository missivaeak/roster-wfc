package main

import (
	"log"
	"net/http"

	"github.com/missivaeak/roster-wfc/backend/handlers"
	"github.com/missivaeak/roster-wfc/backend/socket"
)

func main() {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("./static")))
	mux.HandleFunc("/ws", socket.MakeHandler(handlers.Handle, handlers.HandleConnect))

	log.Println("Listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

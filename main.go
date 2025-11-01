package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

//go:embed all:client/build
var client embed.FS

func handleExample(w http.ResponseWriter, r *http.Request) {
	log.Println("Request received")
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	clientFS, err := fs.Sub(client, "client/build")
	clientFSServer := http.FileServerFS(clientFS)
	if err != nil {
		log.Fatal(err)
	}
	router := http.NewServeMux()

	router.Handle("/", clientFSServer)
	router.Handle("/_app/*", clientFSServer)
	router.HandleFunc("/HELLO", handleExample)

	port := os.Getenv("DEV_PORT")
	server := http.Server{
		Addr:    port,
		Handler: router,
	}

	fmt.Printf("Server listening on port: %s\n", port)
	err = server.ListenAndServe()
	if err != nil {
		log.Fatalln(err)
	}
}

package main

import (
	"app"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/suger-131997/govite"
)

//go:embed all:dist
var dist embed.FS

func main() {
	distFS, err := fs.Sub(dist, "dist")
	if err != nil {
		log.Fatal(err)
	}

	hf, err := govite.New(distFS, govite.WithDefaultTitle("Go + Vite Demo"))
	if err != nil {
		log.Fatal(err)
	}
	hf.SetOnError(func(err error) {
		log.Printf("govite error: %v", err)
	})

	mux, err := app.NewRouter(hf, http.FileServerFS(distFS))
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	fmt.Printf("Server started at http://localhost%s\n", addr)

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	log.Fatal(server.ListenAndServe())
}

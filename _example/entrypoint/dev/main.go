package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"app"

	"github.com/suger-131997/govite/dev"
)

func main() {
	var (
		isGenMode = flag.Bool("gen", false, "generate entry points and type definitions, then exit")
	)
	flag.Parse()

	hf, entryPointGen, propsTypeDefGen, err := dev.New(dev.WithDefaultTitle("Go + Vite Demo"), dev.WithTypeDefDir("./types"))
	if err != nil {
		log.Fatal(err)
	}
	hf.SetOnError(func(err error) {
		log.Printf("govite error: %v", err)
	})

	mux, err := app.NewRouter(hf, http.FileServerFS(os.DirFS("./public")))
	if err != nil {
		log.Fatal(err)
	}

	mux.Handle("/__govite/reload", dev.ReloadHandler())
	mux.Handle("/assets/", http.FileServerFS(os.DirFS(".")))

	if err := entryPointGen.GenerateConfig(); err != nil {
		log.Fatal(err)
	}

	if err := propsTypeDefGen.Generate(); err != nil {
		log.Fatal(err)
	}

	if *isGenMode {
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	fmt.Printf("Server started at http://localhost:%s\n", port)

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	log.Fatal(server.ListenAndServe())
}

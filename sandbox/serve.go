//go:build !(js && wasm)

package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// serve runs the examples as a normal server: go run . -addr :8790
// go run . -list prints the example slugs as JSON (the docs build reads it).
func serve(h http.Handler) {
	addr := flag.String("addr", "127.0.0.1:8790", "listen address")
	list := flag.Bool("list", false, "print the example slugs as JSON and exit")
	flag.Parse()
	if *list {
		slugs := []string{}
		for _, e := range examples.All() {
			slugs = append(slugs, e.Slug)
		}
		for _, p := range examples.Panels() {
			slugs = append(slugs, p.ID())
		}
		_ = json.NewEncoder(os.Stdout).Encode(slugs)
		return
	}
	log.Printf("examples on http://%s/sandbox/<slug>", *addr)
	log.Fatal(http.ListenAndServe(*addr, h))
}

package main

import (
	"context"
	"github.com/Pizzaro-org/media-service/internal/media"
	"github.com/Pizzaro-org/media-service/internal/storage"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Pizzaro-org/media-service/internal/server"
)

func main() {
	token := os.Getenv("SERVICE_TOKEN")
	if token == "" {
		log.Fatal("SERVICE_TOKEN required")
	}
	store, err := storage.New()
	if err != nil {
		log.Fatal(err)
	}
	api := http.NewServeMux()
	media.RegisterUpload(api, store)
	media.RegisterRead(api, store)
	media.RegisterPromotion(api, store)
	media.RegisterCleanup(api, store)
	probes := http.NewServeMux()
	for _, path := range []string{"GET /health", "GET /ready"} {
		probes.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/ready" {
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				ok, err := store.Client.BucketExists(ctx, store.Bucket)
				if err != nil || !ok {
					w.WriteHeader(503)
					return
				}
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"ok"}`))
		})
	}
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           server.New(probes, api, token),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

package media

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Pizzaro-org/media-service/internal/storage"
	"github.com/minio/minio-go/v7"
)

func RegisterCleanup(mux *http.ServeMux, store *storage.Store) {
	mux.HandleFunc("POST /api/cleanup-temp", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		cutoff := time.Now().Add(-24 * time.Hour)
		deleted := make([]string, 0)
		for object := range store.Client.ListObjects(ctx, store.Bucket, minio.ListObjectsOptions{
			Prefix:    "temp-uploads/",
			Recursive: true,
		}) {
			if object.Err != nil {
				http.Error(w, "cannot list objects", http.StatusBadGateway)
				return
			}
			name := strings.TrimPrefix(object.Key, "temp-uploads/")
			if !strings.HasPrefix(object.Key, "temp-uploads/") || !filename.MatchString(name) ||
				object.LastModified.IsZero() || !object.LastModified.Before(cutoff) {
				continue
			}
			if err := store.Client.RemoveObject(ctx, store.Bucket, object.Key, minio.RemoveObjectOptions{}); err != nil {
				http.Error(w, "cannot remove object", http.StatusBadGateway)
				return
			}
			deleted = append(deleted, name)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Deleted []string `json:"deleted"`
			Count   int      `json:"count"`
		}{Deleted: deleted, Count: len(deleted)})
	})
}

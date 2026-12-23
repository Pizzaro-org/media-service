package media

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Pizzaro-org/media-service/internal/storage"
	"github.com/minio/minio-go/v7"
)

func RegisterPromotion(mux *http.ServeMux, store *storage.Store) {
	mux.HandleFunc("POST /api/media/promote", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			URL string `json:"url"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			w.WriteHeader(400)
			return
		}
		name, ok := strings.CutPrefix(in.URL, "/api/media/temp-uploads/")
		if !ok || !filename.MatchString(name) {
			w.WriteHeader(400)
			return
		}
		ctx := r.Context()
		src, dst := "temp-uploads/"+name, "uploads/"+name
		_, err := store.Client.CopyObject(ctx, minio.CopyDestOptions{Bucket: store.Bucket, Object: dst}, minio.CopySrcOptions{Bucket: store.Bucket, Object: src})
		if err != nil {
			if minio.ToErrorResponse(err).StatusCode != 404 {
				w.WriteHeader(502)
				return
			}
			// A previous request may have moved the object before its response was lost.
			if _, err = store.Client.StatObject(ctx, store.Bucket, dst, minio.StatObjectOptions{}); err != nil {
				if minio.ToErrorResponse(err).StatusCode == 404 {
					w.WriteHeader(404)
				} else {
					w.WriteHeader(502)
				}
				return
			}
		} else if err = store.Client.RemoveObject(ctx, store.Bucket, src, minio.RemoveObjectOptions{}); err != nil {
			w.WriteHeader(502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"url": "/api/media/" + dst})
	})
}

package media

import (
	"github.com/Pizzaro-org/media-service/internal/storage"
	"github.com/minio/minio-go/v7"
	"io"
	"net/http"
	"regexp"
)

var filename = regexp.MustCompile("^[a-f0-9]{32}[.](jpg|png|gif|webp)$")

func RegisterRead(mux *http.ServeMux, store *storage.Store) {
	mux.HandleFunc("GET /api/media/{scope}/{filename}", func(w http.ResponseWriter, r *http.Request) {
		scope, name := r.PathValue("scope"), r.PathValue("filename")
		if (scope != "uploads" && scope != "temp-uploads") || !filename.MatchString(name) {
			w.WriteHeader(400)
			return
		}
		obj, err := store.Client.GetObject(r.Context(), store.Bucket, scope+"/"+name, minio.GetObjectOptions{})
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer obj.Close()
		info, err := obj.Stat()
		if err != nil {
			if minio.ToErrorResponse(err).StatusCode == 404 {
				w.WriteHeader(404)
			} else {
				w.WriteHeader(502)
			}
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Type", info.ContentType)
		io.Copy(w, obj)
	})
}

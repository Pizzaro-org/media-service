package media

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"

	"github.com/Pizzaro-org/media-service/internal/storage"
	"github.com/minio/minio-go/v7"
)

func RegisterUpload(mux *http.ServeMux, store *storage.Store) {
	mux.HandleFunc("POST /api/upload", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, "invalid multipart form", http.StatusBadRequest)
			return
		}
		defer r.MultipartForm.RemoveAll()

		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "file required", http.StatusBadRequest)
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "cannot read file", http.StatusBadRequest)
			return
		}
		contentType := http.DetectContentType(data)
		extension := map[string]string{
			"image/jpeg": ".jpg",
			"image/png":  ".png",
			"image/webp": ".webp",
			"image/gif":  ".gif",
		}[contentType]
		if extension == "" {
			http.Error(w, "unsupported image type", http.StatusUnsupportedMediaType)
			return
		}

		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			http.Error(w, "cannot generate file name", http.StatusInternalServerError)
			return
		}
		key := "temp-uploads/" + hex.EncodeToString(id[:]) + extension
		_, err = store.Client.PutObject(r.Context(), store.Bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
			ContentType:      contentType,
			DisableMultipart: true,
		})
		if err != nil {
			http.Error(w, "cannot store file", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(struct {
			URL string `json:"url"`
		}{URL: "/api/media/" + key})
	})
}

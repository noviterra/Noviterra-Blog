package handler

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/zeromicro/go-zero/rest/pathvar"
)

func getUserAvatarFileHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filename := pathvar.Vars(r)["file"]
		if filename == "" || filepath.Base(filename) != filename ||
			!strings.HasPrefix(filename, "avatar") ||
			!strings.HasSuffix(strings.ToLower(filename), ".jpg") {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeFile(w, r, filepath.Join(".", "static", "useravatar", filename))
	}
}

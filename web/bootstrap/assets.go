package bootstrap

import (
	"net/http"
	"strings"

	"go.laravel.com/web"
)

// cacheBuiltAssets lets browsers keep Vite's build output for a year. Each
// file's name carries a hash of its contents, so a new build is a new URL.
type cacheBuiltAssets struct{}

func (cacheBuiltAssets) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if strings.HasPrefix(r.URL.Path, "/build/assets/") && res.Status == http.StatusOK {
		res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	}

	return res
}

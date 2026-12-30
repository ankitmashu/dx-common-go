package httpx

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// routeMethods are the methods a Route can be registered under.
var routeMethods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

// acceptTrailingSlash serves "/user/" as "/user".
//
// Only when the path as sent has no route and the path without its slash does:
// a route registered with a slash, a wildcard and the docs keep theirs. It runs
// ahead of every middleware, so authentication, role gates and the request log
// all see the route's own path.
func acceptTrailingSlash(mux *chi.Mux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 1 && strings.HasSuffix(r.URL.Path, "/") {
			if t := withoutTrailingSlash(r); !hasRoute(mux, r) && hasRoute(mux, t) {
				r = t
			}
		}
		mux.ServeHTTP(w, r)
	})
}

// withoutTrailingSlash is a copy of r; the caller's request is not changed.
func withoutTrailingSlash(r *http.Request) *http.Request {
	u := *r.URL
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = strings.TrimRight(u.RawPath, "/")
	t := new(http.Request)
	*t = *r
	t.URL = &u
	return t
}

// hasRoute reports whether r's path is registered under any method, so a wrong
// method on "/user/" is still answered 405 and not 404.
func hasRoute(mux *chi.Mux, r *http.Request) bool {
	path := r.URL.RawPath
	if path == "" {
		path = r.URL.Path
	}
	for _, m := range routeMethods {
		if mux.Match(chi.NewRouteContext(), m, path) {
			return true
		}
	}
	return false
}

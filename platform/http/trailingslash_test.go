package httpx_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpx "github.com/datakaveri/dx-common-go/platform/http"
	"github.com/datakaveri/dx-common-go/platform/security/identity"
)

// echo answers with its route name and the path the handler was given.
func echo(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(name + " " + r.URL.Path)) }
}

func slashRouter(sub identity.Subject, seen *string) http.Handler {
	return httpx.NewRouter(
		httpx.RouterSpec{
			Base: "/v2", URNs: urns, Docs: echo("docs"),
			Auth: httpx.AuthSpec{Authenticate: authAs(sub)},
			Middleware: []func(http.Handler) http.Handler{func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					*seen = r.URL.Path
					next.ServeHTTP(w, r)
				})
			}},
		},
		httpx.Routes("",
			httpx.GET("/user", echo("me")),
			httpx.PUT("/user", echo("put")),
			httpx.GET("/items", echo("list")),
			httpx.GET("/items/{id}", echo("one")),
			httpx.GET("/own/", echo("own")),
			httpx.GET("/admin", echo("admin"), httpx.Roles("cos_admin")),
			httpx.GET("/files/*", echo("files")),
		),
	)
}

func TestRouter_TrailingSlashIsTheSameRoute(t *testing.T) {
	var seen string
	r := slashRouter(identity.Subject{ID: "u-1"}, &seen)
	for _, tc := range []struct {
		method, path string
		code         int
		body         string
	}{
		{"GET", "/v2/user", 200, "me /v2/user"},
		{"GET", "/v2/user/", 200, "me /v2/user"},
		{"GET", "/v2/user//", 200, "me /v2/user"},
		{"GET", "/v2/user/?a=1", 200, "me /v2/user"},
		{"PUT", "/v2/user/", 200, "put /v2/user"},
		{"GET", "/v2/items/", 200, "list /v2/items"},
		{"GET", "/v2/items/7/", 200, "one /v2/items/7"},
		{"GET", "/v2/items/a%2Fb/", 200, "one /v2/items/a/b"},
		// A route registered with its slash, or a wildcard, keeps it.
		{"GET", "/v2/own/", 200, "own /v2/own/"},
		{"GET", "/v2/files/a/", 200, "files /v2/files/a/"},
		{"GET", "/docs/", 200, "docs /"},
		// The slash opens nothing: same method check, same role check, same 404.
		{"DELETE", "/v2/user/", 405, ""},
		{"GET", "/v2/admin/", 403, ""},
		{"GET", "/v2/nope/", 404, ""},
		{"GET", "/", 404, ""},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.code || (tc.body != "" && rec.Body.String() != tc.body) {
			t.Errorf("%s %s = %d %q, want %d %q", tc.method, tc.path, rec.Code, rec.Body.String(), tc.code, tc.body)
		}
	}
	if rec := get(r, "/v2/nope/"); !strings.Contains(rec.Body.String(), "/v2/nope/") {
		t.Errorf("an unknown path is reported as sent, got %s", rec.Body.String())
	}
	if get(r, "/v2/user/"); seen != "/v2/user" {
		t.Errorf("middleware saw %q, want the route's own path", seen)
	}
}

func TestRouter_TrailingSlashStillNeedsASubject(t *testing.T) {
	var seen string
	if rec := get(slashRouter(identity.Subject{}, &seen), "/v2/user/"); rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestRouter_TrailingSlashLeavesTheCallersRequestAlone(t *testing.T) {
	var seen string
	req := httptest.NewRequest(http.MethodGet, "/v2/user/", nil).WithContext(context.Background())
	slashRouter(identity.Subject{ID: "u-1"}, &seen).ServeHTTP(httptest.NewRecorder(), req)
	if req.URL.Path != "/v2/user/" {
		t.Errorf("request path changed to %q", req.URL.Path)
	}
}

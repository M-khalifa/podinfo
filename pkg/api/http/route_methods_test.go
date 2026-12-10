// Copyright 2026 Stefan Prodan.
// SPDX-License-Identifier: Apache-2.0

package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegisterHandlers_Methods(t *testing.T) {
	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodPost, "/echo", http.StatusAccepted},
		{http.MethodPut, "/echo", http.StatusAccepted},
		{http.MethodPost, "/echo/a/b", http.StatusAccepted},
		{http.MethodPut, "/echo/a/b", http.StatusAccepted},
		{http.MethodPost, "/api/echo", http.StatusAccepted},
		{http.MethodPut, "/api/echo", http.StatusAccepted},
		{http.MethodPost, "/api/echo/a/b", http.StatusAccepted},
		{http.MethodPut, "/api/echo/a/b", http.StatusAccepted},
		{http.MethodGet, "/echo", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/echo", http.StatusMethodNotAllowed},
		{http.MethodGet, "/echo/a", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/echo/a", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/echo", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/echo", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/echo/a", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/echo/a", http.StatusMethodNotAllowed},
		{http.MethodGet, "/chunked/0", http.StatusOK},
		{http.MethodPost, "/chunked/0", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/chunked/1", http.StatusMethodNotAllowed},
		{http.MethodPost, "/chunked", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/chunked", http.StatusMethodNotAllowed},
		{http.MethodGet, "/metrics", http.StatusOK},
		{http.MethodHead, "/metrics", http.StatusOK},
		{http.MethodPost, "/metrics", http.StatusMethodNotAllowed},
		{http.MethodPut, "/metrics", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/metrics", http.StatusMethodNotAllowed},
	}

	for _, prefix := range []string{"/", "/podinfo"} {
		srv := NewMockServer()
		srv.config.Prefix = normalizePrefix(prefix)
		srv.registerHandlers()
		base := strings.TrimSuffix(srv.config.Prefix, "/")

		for _, c := range cases {
			t.Run(prefix+" "+c.method+" "+c.path, func(t *testing.T) {
				rr := httptest.NewRecorder()
				srv.router.ServeHTTP(rr, httptest.NewRequest(c.method, base+c.path, strings.NewReader("hello")))
				if rr.Code != c.want {
					t.Errorf("%s %s returned %d, want %d", c.method, base+c.path, rr.Code, c.want)
				}
			})
		}
	}
}

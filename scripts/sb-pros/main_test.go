package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetRejectsARedirectToABotCheck(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/forum/thread", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/verify/session", http.StatusFound)
	})
	mux.HandleFunc("/verify/session", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>verify you are human</html>"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	if _, err := get(srv.URL + "/forum/thread"); err == nil {
		t.Fatal("want an error when the page redirects to a bot check")
	}
}

package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserEvents(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantErr    error
		wantAnyErr bool
		wantCount  int
	}{
		{name: "success", body: `[{"type":"PushEvent","repo":{"name":"a/b"}},{"type":"ForkEvent","repo":{"name":"c/d"}}]`, status: 200, wantAnyErr: false, wantCount: 2},
		{name: "user not found", status: 404, wantErr: ErrUserNotFound},
		{name: "server error", status: 500, wantAnyErr: true},
		{name: "broken json", body: "[{", status: 200, wantAnyErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer srv.Close()

			c := NewClient()
			c.baseURL = srv.URL

			events, err := c.UserEvents(context.Background(), "ookioy")

			if tt.wantErr != nil {
				if errors.Is(err, tt.wantErr) {
					return
				}
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
			if tt.wantAnyErr {
				if err != nil {
					return
				}
				t.Fatalf("got no error, want any error")
			}
			if err != nil {
				t.Fatalf("got %v, want no error", err)
			}

			if len(events) != tt.wantCount {
				t.Fatalf("got %d events, want %d", len(events), tt.wantCount)
			}
			if events[0].Type != "PushEvent" {
				t.Errorf("got type %q, want %q", events[0].Type, "PushEvent")
			}
			if events[0].Repo.Name != "a/b" {
				t.Errorf("got repo %q, want %q", events[0].Repo.Name, "a/b")
			}
		})
	}
}

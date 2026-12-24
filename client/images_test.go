package client_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/images"
)

func TestClientUploadImage(t *testing.T) {
	c := newSharingClient(t)
	ctx := context.Background()
	data := []byte("\x89PNG\r\n\x1a\nrest")
	img, err := images.Prepare(data)
	if err != nil {
		t.Fatal(err)
	}
	path, err := c.UploadImage(ctx, `my "best" photo.png`, data)
	if err != nil || path != img.Path() {
		t.Fatalf("UploadImage = %q, %v, want %q", path, err, img.Path())
	}
	resp, err := http.Get(c.BaseURL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got, _ := io.ReadAll(resp.Body); string(got) != string(data) {
		t.Errorf("the server holds %q", got)
	}

	// A refusal carries the server's wording.
	_, err = c.UploadImage(ctx, "x.svg", []byte("<svg></svg>"))
	var e *client.Error
	if !errors.As(err, &e) || e.Status != http.StatusUnsupportedMediaType || e.Message != images.ErrUnsupported.Error() {
		t.Errorf("SVG: %v", err)
	}
	c.Token = "wrong"
	if _, err := c.UploadImage(ctx, "a.png", data); !client.IsUnauthorized(err) {
		t.Errorf("wrong token: %v", err)
	}
}

// A request's own deadline holds, not the shorter default: an upload may
// take longer.
func TestClientDeadlineOverridesTheDefaultTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		io.WriteString(w, "[]")
	}))
	defer srv.Close()
	c := client.New(srv.URL, "tok")
	c.HTTP.Timeout = 10 * time.Millisecond
	if _, err := c.List(context.Background(), ""); !client.IsUnreachable(err) {
		t.Errorf("without a deadline: %v, want a timeout", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := c.List(ctx, ""); err != nil {
		t.Errorf("with a deadline: %v", err)
	}
}

package router_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/johansundell/scribble/images"
	"github.com/johansundell/scribble/router"
)

// The API's image upload, for the desktop app (#279).
func TestImagesAPI_Upload(t *testing.T) {
	e := newWebEnv(t)
	upload := func(token, name string, data []byte) *httptest.ResponseRecorder {
		req := imageUpload(t, "/images", name, data)
		req.Header.Del("Origin")
		req.Header.Set(router.ClientHeader, fmt.Sprintf("test/%d", router.APILevel))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		return e.do(req)
	}
	data := pngOf(t, 3)
	for _, token := range []string{"", "wrong"} {
		if w := upload(token, "a.png", data); w.Code != http.StatusUnauthorized {
			t.Errorf("upload with token %q = %d, want 401", token, w.Code)
		}
	}
	if list, _ := e.store.ListImages(context.Background()); len(list) != 0 {
		t.Fatalf("stored %d images without a login", len(list))
	}

	want := prepared(t, data).Path()
	if got := uploaded(t, upload("secret-token", "photo.gif", data)); got != want {
		t.Errorf("url = %q, want %q", got, want)
	}
	if w := e.do(get(want)); w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), data) {
		t.Errorf("GET %s = %d, %d bytes", want, w.Code, w.Body.Len())
	}

	wantBody(t, upload("secret-token", "x.png", []byte("<svg></svg>")), http.StatusUnsupportedMediaType, `{"error":"`+images.ErrUnsupported.Error()+`"}`)
	big := append(pngOf(t, 1), make([]byte, images.MaxBytes)...)
	wantBody(t, upload("secret-token", "big.png", big), http.StatusRequestEntityTooLarge, `{"error":"`+images.ErrTooLarge.Error()+`"}`)

	req := httptest.NewRequest("POST", "/images", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	if w := e.do(req); w.Code != http.StatusBadRequest {
		t.Errorf("no file = %d, want 400", w.Code)
	}
	if list, _ := e.store.ListImages(context.Background()); len(list) != 1 {
		t.Errorf("stored %d images, want 1", len(list))
	}
}

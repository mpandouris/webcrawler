package crawler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch(t *testing.T) {
	const htmlBody = `<html><a href="/x">x</a></html>`

	tcs := []struct {
		Description string
		Status      int
		ContentType string
		Body        string
		CloseServer bool // close the server before fetching to force a transport error
		WantErr     bool
		WantBody    string // expected body to read back when WantErr is false
	}{
		{
			Description: "plain text/html is returned",
			Status:      http.StatusOK,
			ContentType: "text/html",
			Body:        htmlBody,
			WantErr:     false,
			WantBody:    htmlBody,
		},
		{
			Description: "text/html with a charset parameter is returned",
			Status:      http.StatusOK,
			ContentType: "text/html; charset=utf-8",
			Body:        htmlBody,
			WantErr:     false,
			WantBody:    htmlBody,
		},
		{
			Description: "non-html content type is rejected",
			Status:      http.StatusOK,
			ContentType: "application/pdf",
			Body:        htmlBody,
			WantErr:     true,
		},
		{
			Description: "image content type is rejected",
			Status:      http.StatusOK,
			ContentType: "image/png",
			Body:        htmlBody,
			WantErr:     true,
		},
		{
			Description: "missing content type is rejected",
			Status:      http.StatusOK,
			ContentType: "",
			Body:        htmlBody,
			WantErr:     true,
		},
		{
			Description: "fail with 404",
			Status:      http.StatusNotFound,
			ContentType: "text/html",
			Body:        htmlBody,
			WantErr:     true,
		},
		{
			Description: "fail with 500",
			Status:      http.StatusInternalServerError,
			ContentType: "text/html",
			Body:        htmlBody,
			WantErr:     true,
		},
		{
			Description: "transport error when the server is down",
			CloseServer: true,
			WantErr:     true,
		},
	}

	for _, tc := range tcs {
		stubServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", tc.ContentType)
			w.WriteHeader(tc.Status)
			_, _ = io.WriteString(w, tc.Body)
		}))

		client := stubServer.Client()
		url := stubServer.URL
		if tc.CloseServer {
			// Close now so the connection is refused; skip the deferred close below.
			stubServer.Close()
		}

		body, err := Fetch(client, url)

		if tc.WantErr {
			if err == nil {
				t.Errorf("%s: expected an error, got nil", tc.Description)
			}
			if body != nil {
				body.Close()
				t.Errorf("%s: expected nil body on error, got non-nil", tc.Description)
			}
		} else if err != nil {
			t.Errorf("%s: unexpected error: %v", tc.Description, err)
		} else if body == nil {
			t.Errorf("%s: expected a body, got nil", tc.Description)
		} else {
			got, readErr := io.ReadAll(body)
			body.Close()
			if readErr != nil {
				t.Errorf("%s: reading body: %v", tc.Description, readErr)
			} else if string(got) != tc.WantBody {
				t.Errorf("%s: body = %q, want %q", tc.Description, got, tc.WantBody)
			}
		}

		if !tc.CloseServer {
			stubServer.Close()
		}
	}
}

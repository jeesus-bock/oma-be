package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReverseHandler(t *testing.T) {
	handler := newHandler()

	tests := []struct {
		name     string
		method   string
		target   string
		wantCode int
		wantBody string
	}{
		{
			name:     "ascii",
			method:   http.MethodGet,
			target:   "/reverse/hello",
			wantCode: http.StatusOK,
			wantBody: "olleh",
		},
		{
			name:     "utf8",
			method:   http.MethodGet,
			target:   "/reverse/päivä",
			wantCode: http.StatusOK,
			wantBody: "äviäp",
		},
		{
			name:     "url-encoded space",
			method:   http.MethodGet,
			target:   "/reverse/hello%20world",
			wantCode: http.StatusOK,
			wantBody: "dlrow olleh",
		},
		{
			name:     "empty value",
			method:   http.MethodGet,
			target:   "/reverse/",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "wrong method",
			method:   http.MethodPost,
			target:   "/reverse/hello",
			wantCode: http.StatusMethodNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			if tc.wantCode == http.StatusOK && rec.Body.String() != tc.wantBody {
				t.Fatalf("body = %q, want %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

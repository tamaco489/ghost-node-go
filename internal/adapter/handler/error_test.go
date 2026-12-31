package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	tests := map[string]struct {
		err        apiError
		wantStatus int
		wantCode   string
		wantMsg    string
		wantBody   string
	}{
		"400 の入力の誤り": {
			err:        newInvalidParameterError("raid_id must be a positive integer"),
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_parameter",
			wantMsg:    "raid_id must be a positive integer",
			wantBody:   `{"error":{"code":"invalid_parameter","message":"raid_id must be a positive integer"}}`,
		},
		"500 の内部の誤り": {
			err:        newInternalError(),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
			wantMsg:    "internal server error",
			wantBody:   `{"error":{"code":"internal_error","message":"internal server error"}}`,
		},
		"message の引用符と改行を JSON として正しく書く": {
			err:        newInvalidParameterError("say \"hi\"\nthen \\ end"),
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_parameter",
			wantMsg:    "say \"hi\"\nthen \\ end",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			if err := writeError(rec, tt.err); err != nil {
				t.Fatalf("writeError() error = %v", err)
			}

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if ct := rec.Result().Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want %q", ct, "application/json")
			}

			var got errorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("body is not valid JSON: %v, body = %q", err, rec.Body.String())
			}
			if got.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", got.Error.Code, tt.wantCode)
			}
			if got.Error.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", got.Error.Message, tt.wantMsg)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

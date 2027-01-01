package handler

import (
	"math"
	"testing"
)

func TestParseBearerToken(t *testing.T) {
	tests := map[string]struct {
		input string
		want  int64
		ok    bool
	}{
		"アクセストークンを読む":            {input: "Bearer user-123", want: 123, ok: true},
		"小文字の bearer も受ける":       {input: "bearer user-123", want: 123, ok: true},
		"大文字の BEARER と複数の空白も受ける": {input: "BEARER   user-123", want: 123, ok: true},
		"空の文字列は断る":               {input: ""},
		"Bearer だけは断る":           {input: "Bearer"},
		"Bearer がなければ断る":         {input: "user-123"},
		"番号がなければ断る":              {input: "Bearer user-"},
		"番号の 0 は断る":              {input: "Bearer user-0"},
		"番号の先頭の 0 は断る":           {input: "Bearer user-01"},
		"大文字の USER は断る":          {input: "Bearer USER-123"},
		"リフレッシュトークンは断る":          {input: "Bearer refresh-123"},
		"後ろに余分な文字があれば断る":         {input: "Bearer user-123 x"},
		"Basic は断る":              {input: "Basic user-123"},
		"接頭辞のない番号は断る":            {input: "Bearer 123"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := parseBearerToken(tt.input)
			if got != tt.want || ok != tt.ok {
				t.Errorf("parseBearerToken(%q) = %d, %t, want %d, %t", tt.input, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestParseRefreshToken(t *testing.T) {
	tests := map[string]struct {
		input string
		want  int64
		ok    bool
	}{
		"リフレッシュトークンを読む": {input: "refresh-123", want: 123, ok: true},
		"アクセストークンは断る":   {input: "user-123"},
		"番号の 0 は断る":     {input: "refresh-0"},
		"接頭辞のない番号は断る":   {input: "123"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := parseRefreshToken(tt.input)
			if got != tt.want || ok != tt.ok {
				t.Errorf("parseRefreshToken(%q) = %d, %t, want %d, %t", tt.input, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestFormatToken(t *testing.T) {
	tests := map[string]struct {
		userID      int64
		wantAccess  string
		wantRefresh string
	}{
		"最小の 1 がもとに戻る":     {userID: 1, wantAccess: "user-1", wantRefresh: "refresh-1"},
		"int64 の最大値がもとに戻る": {userID: math.MaxInt64, wantAccess: "user-9223372036854775807", wantRefresh: "refresh-9223372036854775807"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			access := formatAccessToken(tt.userID)
			if access != tt.wantAccess {
				t.Errorf("formatAccessToken(%d) = %q, want %q", tt.userID, access, tt.wantAccess)
			}
			refresh := formatRefreshToken(tt.userID)
			if refresh != tt.wantRefresh {
				t.Errorf("formatRefreshToken(%d) = %q, want %q", tt.userID, refresh, tt.wantRefresh)
			}
			gotID, ok := parseBearerToken("Bearer " + access)
			if !ok || gotID != tt.userID {
				t.Errorf("parseBearerToken round-trip failed: got %d, %t, want %d, true", gotID, ok, tt.userID)
			}
			gotID, ok = parseRefreshToken(refresh)
			if !ok || gotID != tt.userID {
				t.Errorf("parseRefreshToken round-trip failed: got %d, %t, want %d, true", gotID, ok, tt.userID)
			}
		})
	}
}

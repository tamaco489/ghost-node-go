package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// countBody は、整数の項目 count を読む構造体を表す。
// 項目がないことと null を区別するため、ポインタで受ける。
type countBody struct {
	Count *int64 `json:"count"`
}

// baseBody は、埋め込まれる構造体を表す。
type baseBody struct {
	E *int64 `json:"e"`
}

// nestedNullBody は、入れ子と埋め込みの中の項目を確かめる構造体を表す。
type nestedNullBody struct {
	baseBody
	Count *int64      `json:"count"`
	In    *countBody  `json:"in"`
	L     []countBody `json:"l"`
}

// nestedBody は、深さを確かめる本文を作る。
// 最上位のオブジェクトを 1 段目として、depth 段の入れ子にする。
func nestedBody(depth int) string {
	return `{"count":1,"x":` + strings.Repeat("[", depth-1) + "0" +
		strings.Repeat("]", depth-1) + `}`
}

// valuesBody は、値の数を確かめる本文を作る。
// 最上位のオブジェクト、count の 1、配列、配列の中の 0 を数えて、
// 合計が total 個になるようにする。total は 3 以上にする。
func valuesBody(total int) string {
	zeros := make([]string, total-3)
	for i := range zeros {
		zeros[i] = "0"
	}
	return `{"count":1,"x":[` + strings.Join(zeros, ",") + `]}`
}

// sizedBody は、長さが size バイトの本文を作る。
func sizedBody(size int) string {
	prefix := `{"count":1,"x":"`
	suffix := `"}`
	return prefix + strings.Repeat("a", size-len(prefix)-len(suffix)) + suffix
}

func TestDecodeJSONBody(t *testing.T) {
	ptr := func(v int64) *int64 { return &v }

	tests := map[string]struct {
		body        string
		opts        []jsonBodyOption
		wantCount   *int64
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		"count だけの本文は受ける": {
			body:      `{"count":1}`,
			wantCount: ptr(1),
		},
		"知らない項目が null でも、無視するときは受ける": {
			body:      `{"count":1,"x":null}`,
			wantCount: ptr(1),
		},
		"知らない項目が値を持っていても、無視するときは受ける": {
			body:      `{"count":1,"x":2}`,
			wantCount: ptr(1),
		},
		"読まない項目の大きな数は受ける": {
			body:      `{"x":1e400}`,
			wantCount: nil,
		},
		"読まない項目の大きな数が配列にあっても受ける": {
			body:      `{"x":[1e400,-1e400]}`,
			wantCount: nil,
		},
		"読む項目と並んでも、読まない項目の大きな数は受ける": {
			body:      `{"count":1,"x":1e400}`,
			wantCount: ptr(1),
		},
		"知らない項目の値が不正な UTF-8 なら 400 にする": {
			body:        "{\"count\":1,\"x\":\"\xff\"}",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be valid JSON",
		},
		"知らない項目の名前が不正な UTF-8 なら 400 にする": {
			body:        "{\"count\":1,\"\xff\":1}",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be valid JSON",
		},
		"項目がない本文は受け、count は nil になる": {
			body:      `{}`,
			wantCount: nil,
		},
		"空の本文は 400 にする": {
			body:        ``,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be valid JSON",
		},
		"null の本文は 400 にする": {
			body:        `null`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be a JSON object",
		},
		"配列の本文は 400 にする": {
			body:        `[]`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be a JSON object",
		},
		"オブジェクトが 2 つ続く本文は 400 にする": {
			body:        `{"count":1}{}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be valid JSON",
		},
		"同じ名前の項目が並ぶ本文は 400 にする": {
			body:        `{"count":1,"count":2}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be valid JSON",
		},
		"読まない項目の中で名前が重なる本文は 400 にする": {
			body:        `{"x":{"a":1,"a":2}}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body must be valid JSON",
		},
		"読む項目が null の本文は 400 にする": {
			body:        `{"count":null}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has an invalid member or value",
		},
		"読む項目が小数の本文は 400 にする": {
			body:        `{"count":1.0}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has an invalid member or value",
		},
		"読む項目が文字列の本文は 400 にする": {
			body:        `{"count":"1"}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has an invalid member or value",
		},
		"読む項目が int64 を超える本文は 400 にする": {
			body:        `{"count":9223372036854775808}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has an invalid member or value",
		},
		"読む項目が int64 を下回る本文は 400 にする": {
			body:        `{"count":-9223372036854775809}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has an invalid member or value",
		},
		"知らない項目を断るとき、値があれば 400 にする": {
			body:        `{"count":1,"x":2}`,
			opts:        []jsonBodyOption{rejectUnknownMembers()},
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has an invalid member or value",
		},
		"知らない項目を断るとき、null でも 400 にする": {
			body:        `{"count":1,"x":null}`,
			opts:        []jsonBodyOption{rejectUnknownMembers()},
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has an invalid member or value",
		},
		"入れ子が 16 段ちょうどの本文は受ける": {
			body:      nestedBody(16),
			wantCount: ptr(1),
		},
		"入れ子が 17 段の本文は 400 にする": {
			body:        nestedBody(17),
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body is nested too deeply",
		},
		"値が 10000 個ちょうどの本文は受ける": {
			body:      valuesBody(10000),
			wantCount: ptr(1),
		},
		"値が 10001 個の本文は 400 にする": {
			body:        valuesBody(10001),
			wantStatus:  http.StatusBadRequest,
			wantCode:    "invalid_parameter",
			wantMessage: "request body has too many values",
		},
		"本文がちょうど 1 MiB なら受ける": {
			body:      sizedBody(1 << 20),
			wantCount: ptr(1),
		},
		"本文が 1 MiB を 1 バイト超えたら 413 にする": {
			body:        sizedBody(1<<20 + 1),
			wantStatus:  http.StatusRequestEntityTooLarge,
			wantCode:    "body_too_large",
			wantMessage: "request body must be 1 MiB or less",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			var got countBody
			e := decodeJSONBody(rec, req, &got, tt.opts...)

			if tt.wantStatus != 0 {
				if e == nil {
					t.Fatalf("decodeJSONBody() = nil, want status %d", tt.wantStatus)
				}
				if e.status != tt.wantStatus {
					t.Errorf("status = %d, want %d", e.status, tt.wantStatus)
				}
				if e.code != tt.wantCode {
					t.Errorf("code = %q, want %q", e.code, tt.wantCode)
				}
				if e.message != tt.wantMessage {
					t.Errorf("message = %q, want %q", e.message, tt.wantMessage)
				}
				return
			}

			if e != nil {
				t.Fatalf("decodeJSONBody() = %+v, want nil", *e)
			}
			switch {
			case tt.wantCount == nil && got.Count != nil:
				t.Errorf("Count = %d, want nil", *got.Count)
			case tt.wantCount != nil && got.Count == nil:
				t.Errorf("Count = nil, want %d", *tt.wantCount)
			case tt.wantCount != nil && *got.Count != *tt.wantCount:
				t.Errorf("Count = %d, want %d", *got.Count, *tt.wantCount)
			}
		})
	}
}

func TestDecodeJSONBodyNested(t *testing.T) {
	const wantMessage = "request body has an invalid member or value"

	tests := map[string]struct {
		body    string
		wantErr bool
	}{
		"入れ子の項目が null なら 400 にする": {
			body:    `{"count":1,"in":{"count":null}}`,
			wantErr: true,
		},
		"入れ子の項目の型が違えば 400 にする": {
			body:    `{"count":1,"in":{"count":"x"}}`,
			wantErr: true,
		},
		"入れ子の項目が値を持てば受ける": {
			body:    `{"count":1,"in":{"count":2}}`,
			wantErr: false,
		},
		"入れ子の知らない項目の大きな数は受ける": {
			body:    `{"count":1,"in":{"other":1e400}}`,
			wantErr: false,
		},
		"入れ子の知らない項目が null でも受ける": {
			body:    `{"count":1,"in":{"other":null}}`,
			wantErr: false,
		},
		"入れ子の構造体そのものが null なら 400 にする": {
			body:    `{"count":1,"in":null}`,
			wantErr: true,
		},
		"スライスの要素の項目が null なら 400 にする": {
			body:    `{"count":1,"l":[{"count":null}]}`,
			wantErr: true,
		},
		"スライスの要素そのものが null なら 400 にする": {
			body:    `{"count":1,"l":[null]}`,
			wantErr: true,
		},
		"スライスの要素の型が違えば 400 にする": {
			body:    `{"count":1,"l":[{"count":"x"}]}`,
			wantErr: true,
		},
		"スライスの要素が値を持てば受ける": {
			body:    `{"count":1,"l":[{"count":2},{"count":3}]}`,
			wantErr: false,
		},
		"スライスそのものが null なら 400 にする": {
			body:    `{"count":1,"l":null}`,
			wantErr: true,
		},
		"埋め込み構造体の項目が null なら 400 にする": {
			body:    `{"count":1,"e":null}`,
			wantErr: true,
		},
		"埋め込み構造体の項目が値を持てば受ける": {
			body:    `{"count":1,"e":2}`,
			wantErr: false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			var got nestedNullBody
			e := decodeJSONBody(rec, req, &got)

			if !tt.wantErr {
				if e != nil {
					t.Fatalf("decodeJSONBody() = %+v, want nil", *e)
				}
				return
			}
			if e == nil {
				t.Fatal("decodeJSONBody() = nil, want 400")
			}
			if e.status != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", e.status, http.StatusBadRequest)
			}
			if e.message != wantMessage {
				t.Errorf("message = %q, want %q", e.message, wantMessage)
			}
		})
	}
}

func TestDecodeJSONBodyMessageIsFixed(t *testing.T) {
	// message は、本文の値や項目名を含まない固定の文言と完全一致する。
	const wantMessage = "request body has an invalid member or value"

	tests := map[string]struct {
		body string
		opts []jsonBodyOption
	}{
		"型が違う値は、本文の値を message に入れない": {
			body: `{"count":"secret-value"}`,
		},
		"知らない項目を断るときも、本文の値を message に入れない": {
			body: `{"count":1,"secret-key":"secret-value"}`,
			opts: []jsonBodyOption{rejectUnknownMembers()},
		},
		"範囲外の数は、本文の値を message に入れない": {
			body: `{"count":9223372036854775808}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			var got countBody
			e := decodeJSONBody(rec, req, &got, tt.opts...)
			if e == nil {
				t.Fatal("decodeJSONBody() = nil, want error")
			}
			if e.message != wantMessage {
				t.Errorf("message = %q, want %q", e.message, wantMessage)
			}
		})
	}
}

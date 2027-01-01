package handler

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
)

const (
	// maxBodyBytes は、本文の上限 (1 MiB)。
	maxBodyBytes = 1 << 20
	// maxBodyDepth は、入れ子の上限。最上位のオブジェクトを 1 段目と数える。
	maxBodyDepth = 16
	// maxBodyValues は、値の数の上限。
	// 配列とオブジェクトも 1 個と数え、項目の名前は数えない。
	maxBodyValues = 10000
)

// jsonBodyConfig は、decodeJSONBody の動きを決める設定を表す。
type jsonBodyConfig struct {
	rejectUnknown bool
}

// jsonBodyOption は、decodeJSONBody の設定を変える関数を表す。
type jsonBodyOption func(*jsonBodyConfig)

// rejectUnknownMembers は、構造体に無い項目を 400 で断るようにする。
// 指定しないときは、無い項目を無視する。その値は null でもよい。
func rejectUnknownMembers() jsonBodyOption {
	return func(c *jsonBodyConfig) { c.rejectUnknown = true }
}

// decodeJSONBody は、要求の本文を JSON として dst に読む。
// 成功すると nil を返す。失敗すると、応答に書く値を返す。
// dst は構造体のポインタにする。
// 項目がないことと null を区別するため、任意の項目はポインタの型で受ける。
// 読む項目の値が null のときは、入れ子の中の項目も含めて 400 にする。
// DOC: https://pkg.go.dev/encoding/json/v2
func decodeJSONBody[T any](
	w http.ResponseWriter,
	r *http.Request,
	dst *T,
	opts ...jsonBodyOption,
) *apiError {
	var cfg jsonBodyConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			e := newBodyTooLargeError()
			return &e
		}
		e := newInvalidParameterError("request body could not be read")
		return &e
	}

	if bad := scanJSONBody(body); bad != nil {
		return bad
	}

	// 項目の有無と null を、構造体に入れる前に確かめる。
	// 数は解釈せず、本文の書かれたままの値でたどる。
	if hasNullValue(reflect.TypeFor[T](), jsontext.Value(body)) {
		e := newInvalidBodyValueError()
		return &e
	}

	var uopts []json.Options
	if cfg.rejectUnknown {
		uopts = append(uopts, json.RejectUnknownMembers(true))
	}
	if err := json.Unmarshal(body, dst, uopts...); err != nil {
		// err の文章には本文の値が入るため、応答には使わない。
		e := newInvalidBodyValueError()
		return &e
	}
	return nil
}

// newInvalidBodyValueError は、項目や値が正しくないことを表す 400 の値を返す。
func newInvalidBodyValueError() apiError {
	return newInvalidParameterError("request body has an invalid member or value")
}

// scanJSONBody は、構造体に入れる前に本文の形を調べる。
// 1 つの JSON の値であること、重なる名前がないこと、
// 深さと値の数の上限を確かめる。
// 形が正しくないときは、応答に書く値を返す。
func scanJSONBody(body []byte) *apiError {
	dec := jsontext.NewDecoder(bytes.NewReader(body))

	tok, err := dec.ReadToken()
	if err != nil {
		e := newInvalidParameterError("request body must be valid JSON")
		return &e
	}
	if tok.Kind() != '{' {
		e := newInvalidParameterError("request body must be a JSON object")
		return &e
	}

	// 項目の名前の重なりは、jsontext が読むときに検出する。
	type frame struct {
		object   bool
		wantName bool
	}
	stack := []frame{{object: true, wantName: true}}
	values := 1 // 最上位のオブジェクト

	for len(stack) > 0 {
		tok, err := dec.ReadToken()
		if err != nil {
			e := newInvalidParameterError("request body must be valid JSON")
			return &e
		}

		kind := tok.Kind()
		if kind == '}' || kind == ']' {
			stack = stack[:len(stack)-1]
			if n := len(stack); n > 0 && stack[n-1].object {
				stack[n-1].wantName = true
			}
			continue
		}

		top := &stack[len(stack)-1]
		if top.object && top.wantName {
			top.wantName = false
			continue
		}

		values++
		if values > maxBodyValues {
			e := newInvalidParameterError("request body has too many values")
			return &e
		}

		if kind == '{' || kind == '[' {
			if len(stack)+1 > maxBodyDepth {
				e := newInvalidParameterError("request body is nested too deeply")
				return &e
			}
			stack = append(stack, frame{object: kind == '{', wantName: kind == '{'})
			continue
		}

		if top.object {
			top.wantName = true
		}
	}

	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		e := newInvalidParameterError("request body must be valid JSON")
		return &e
	}
	return nil
}

// hasNullValue は、型 rt の値の位置に置かれた v に null があるかを返す。
// v は JSON の値のまま受け、数は解釈しない。
// v が null のときは true を返す。
// 構造体、スライス、配列、マップは、中の要素も同じく調べる。
// 構造体に無い項目は調べない。
// 形が合わないときは false を返し、後の読み込みで 400 にする。
func hasNullValue(rt reflect.Type, v jsontext.Value) bool {
	if v.Kind() == 'n' {
		return true
	}
	switch rt.Kind() {
	case reflect.Pointer:
		return hasNullValue(rt.Elem(), v)
	case reflect.Struct:
		var m map[string]jsontext.Value
		if err := json.Unmarshal(v, &m); err != nil {
			return false
		}
		return hasNullInObject(rt, m)
	case reflect.Slice, reflect.Array:
		var s []jsontext.Value
		if err := json.Unmarshal(v, &s); err != nil {
			return false
		}
		for _, e := range s {
			if hasNullValue(rt.Elem(), e) {
				return true
			}
		}
	case reflect.Map:
		var m map[string]jsontext.Value
		if err := json.Unmarshal(v, &m); err != nil {
			return false
		}
		for _, e := range m {
			if hasNullValue(rt.Elem(), e) {
				return true
			}
		}
	}
	return false
}

// hasNullInObject は、本文のオブジェクト m に null の項目があるかを返す。
// 調べるのは構造体 rt にある項目だけで、入れ子の中も見る。
// 項目の名前は json のタグを優先し、無ければ Go の名前を使う。
// 名前のないタグ付きの埋め込み構造体は、中の項目を同じ階層として調べる。
// DOC: https://pkg.go.dev/encoding/json/v2#Unmarshal
func hasNullInObject(rt reflect.Type, m map[string]jsontext.Value) bool {
	for f := range rt.Fields() {
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")

		if f.Anonymous && name == "" {
			if inner := structType(f.Type); inner != nil {
				if hasNullInObject(inner, m) {
					return true
				}
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		if v, ok := m[name]; ok && hasNullValue(f.Type, v) {
			return true
		}
	}
	return false
}

// structType は、t が構造体かそのポインタのとき、構造体の型を返す。
// それ以外は nil を返す。
func structType(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	return t
}

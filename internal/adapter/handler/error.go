package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// apiError は、エラーの応答に書く値を表す。
// ヘッダーは含めない。Allow などは呼ぶ側が先に付ける。
type apiError struct {
	status  int
	code    string
	message string
}

// errorBody は、エラーの応答の本文の形を表す。
type errorBody struct {
	Error errorDetail `json:"error"`
}

// errorDetail は、本文の error の中身を表す。
type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// newInvalidParameterError は、入力の誤りを表す 400 の値を返す。
// message には、利用者に伝える英語の文章を渡す。
func newInvalidParameterError(message string) apiError {
	return apiError{
		status:  http.StatusBadRequest,
		code:    "invalid_parameter",
		message: message,
	}
}

// newInternalError は、内部の誤りを表す 500 の値を返す。
// 理由は応答に入れないので、引数は取らない。
func newInternalError() apiError {
	return apiError{
		status:  http.StatusInternalServerError,
		code:    "internal_error",
		message: "internal server error",
	}
}

// writeError は、e をエラーの応答として書く。
// JSON にできない場合は、何も書かずに error を返す。
// DOC: https://pkg.go.dev/encoding/json#Marshal
func writeError(w http.ResponseWriter, e apiError) error {
	body, err := json.Marshal(errorBody{
		Error: errorDetail{Code: e.code, Message: e.message},
	})
	if err != nil {
		return fmt.Errorf("marshal error body: %w", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.status)
	// 書き込みの失敗は相手が切断したときで、返せるものがない。
	_, _ = w.Write(body)
	return nil
}

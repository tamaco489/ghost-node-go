// Package config は、サーバーの設定値を環境変数から読み取る。
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// DB は DB 接続の設定値をまとめる。
type DB struct {
	Host     string
	Port     uint16
	User     string
	Password string
	Name     string
}

// LoadDB は環境変数から DB 接続の設定値を読み取り、返す。
// 環境変数は DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME を使う。
// 足りないものと空のものがあれば、その名前をすべて入れたエラーを返す。
// DB_PORT が 1 から 65535 の整数でなければ、エラーを返す。
func LoadDB(getenv func(string) string) (DB, error) {
	var missing []string
	host := getenv("DB_HOST")
	if host == "" {
		missing = append(missing, "DB_HOST")
	}
	portStr := getenv("DB_PORT")
	if portStr == "" {
		missing = append(missing, "DB_PORT")
	}
	user := getenv("DB_USER")
	if user == "" {
		missing = append(missing, "DB_USER")
	}
	password := getenv("DB_PASSWORD")
	if password == "" {
		missing = append(missing, "DB_PASSWORD")
	}
	name := getenv("DB_NAME")
	if name == "" {
		missing = append(missing, "DB_NAME")
	}

	if len(missing) > 0 {
		return DB{}, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}

	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil || port == 0 {
		return DB{}, errors.New("DB_PORT must be an integer between 1 and 65535")
	}

	return DB{
		Host:     host,
		Port:     uint16(port),
		User:     user,
		Password: password,
		Name:     name,
	}, nil
}

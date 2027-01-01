package config

import (
	"testing"
)

func TestLoadDB(t *testing.T) {
	tests := map[string]struct {
		env     map[string]string
		want    DB
		wantErr string
	}{
		"すべてそろうと読める": {
			env: map[string]string{
				"DB_HOST":     "localhost",
				"DB_PORT":     "5432",
				"DB_USER":     "myuser",
				"DB_PASSWORD": "mypassword",
				"DB_NAME":     "mydb",
			},
			want: DB{
				Host:     "localhost",
				Port:     5432,
				User:     "myuser",
				Password: "mypassword",
				Name:     "mydb",
			},
		},
		"ポートが 1 の値をとれる": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "1",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			want: DB{
				Host:     "h",
				Port:     1,
				User:     "u",
				Password: "p",
				Name:     "n",
			},
		},
		"ポートが 65535 の値をとれる": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "65535",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			want: DB{
				Host:     "h",
				Port:     65535,
				User:     "u",
				Password: "p",
				Name:     "n",
			},
		},
		"ポートが 0 の値は断る": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "0",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			wantErr: "DB_PORT must be an integer between 1 and 65535",
		},
		"ポートが 65536 の値は断る": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "65536",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			wantErr: "DB_PORT must be an integer between 1 and 65535",
		},
		"ポートが文字を含む値は断る": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "abc",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			wantErr: "DB_PORT must be an integer between 1 and 65535",
		},
		"すべてないと 5 つの名前を返す": {
			env:     map[string]string{},
			wantErr: "missing environment variables: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME",
		},
		"ポートとユーザーとパスワードがないと 3 つの名前を返す": {
			env: map[string]string{
				"DB_HOST": "host",
				"DB_NAME": "dbname",
			},
			wantErr: "missing environment variables: DB_PORT, DB_USER, DB_PASSWORD",
		},
		"ポートが空なら名前を返す": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			wantErr: "missing environment variables: DB_PORT",
		},
		"プラス記号の付いたポートは断る": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "+5432",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			wantErr: "DB_PORT must be an integer between 1 and 65535",
		},
		"負のポートは断る": {
			env: map[string]string{
				"DB_HOST":     "h",
				"DB_PORT":     "-1",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
				"DB_NAME":     "n",
			},
			wantErr: "DB_PORT must be an integer between 1 and 65535",
		},
		"DB_HOST と DB_NAME が欠けるとエラー": {
			env: map[string]string{
				"DB_PORT":     "5432",
				"DB_USER":     "u",
				"DB_PASSWORD": "p",
			},
			wantErr: "missing environment variables: DB_HOST, DB_NAME",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			getenv := func(key string) string {
				return tc.env[key]
			}
			got, err := LoadDB(getenv)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("got err %v, want %q", err, tc.wantErr)
					return
				}
				if got != (DB{}) {
					t.Errorf("got %+v, want empty DB on error", got)
					return
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

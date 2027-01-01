package handler

import (
	"strconv"
	"strings"
)

const (
	accessTokenPrefix  = "user-"
	refreshTokenPrefix = "refresh-"
)

// parseBearerToken は Authorization ヘッダーの値から userID を取り出す。
// Bearer スキームと accessTokenPrefix を確かめて、番号だけ返す。
func parseBearerToken(authorization string) (int64, bool) {
	scheme, rest, hasSpace := strings.Cut(authorization, " ")
	if !hasSpace || rest == "" {
		return 0, false
	}

	if !strings.EqualFold(scheme, "Bearer") {
		return 0, false
	}

	rest = strings.TrimLeft(rest, " ")

	withoutPrefix, hasPrefix := strings.CutPrefix(rest, accessTokenPrefix)
	if !hasPrefix {
		return 0, false
	}

	id, ok := parseID(withoutPrefix)
	return id, ok
}

// parseRefreshToken はリフレッシュトークンから userID を取り出す。
// refreshTokenPrefix を確かめて、番号だけ返す。
func parseRefreshToken(token string) (int64, bool) {
	withoutPrefix, hasPrefix := strings.CutPrefix(token, refreshTokenPrefix)
	if !hasPrefix {
		return 0, false
	}

	id, ok := parseID(withoutPrefix)
	return id, ok
}

// formatAccessToken は userID をアクセストークンの文字列にする。
func formatAccessToken(userID int64) string {
	return accessTokenPrefix + strconv.FormatInt(userID, 10)
}

// formatRefreshToken は userID をリフレッシュトークンの文字列にする。
func formatRefreshToken(userID int64) string {
	return refreshTokenPrefix + strconv.FormatInt(userID, 10)
}

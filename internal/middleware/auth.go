package middleware

import (
	"OneGo/internal/service"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

func Auth(r *ghttp.Request) {
	noAuthPaths := []string{
		"/api/v1/auth/login",
		"/api/v1/auth/register",
		"/api/v1/auth/refresh-token",
		"/api/v1/bookmarks/public", // 公开书签API，无需登录
		"/api/v1/categories",       // 分类API，无需登录
		"/api/v1/daily/quote",      // 每日一句API，无需登录
	}
	isNoAuth := false
	for _, path := range noAuthPaths {
		if r.URL.Path == path {
			isNoAuth = true
			break
		}
	}
	if isNoAuth {
		r.Middleware.Next()
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		r.Response.WriteStatus(401, "Missing authorization header")
		r.Exit()
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		r.Response.WriteStatus(401, "Invalid authorization header format")
		r.Exit()
	}

	token := parts[1]
	jwtService := service.SVC.Jwt

	if jwtService.IsTokenDisabled(token) {
		r.Response.WriteStatus(401, "Token has been revoked")
		r.Exit()
	}

	claims, err := jwtService.ParseAccessToken(token)
	if err != nil {
		r.Response.WriteStatus(401, "Invalid token: "+err.Error())
		r.Exit()
	}

	userId := claims.UserID

	r.SetParam("userid", userId)
	r.SetParam("username", claims.Username)
	r.SetCtxVar("token", token)
	if claims.IsAdmin {
		r.SetParam("super", true)
	} else {
		r.SetParam("super", false)
	}

	twoFactor := claims.TwoFactor
	totpPaths := []string{
		"/api/v1/auth/totp/status",
		"/api/v1/auth/totp/setup",
		"/api/v1/auth/totp/enable",
		"/api/v1/auth/totp/disable",
		"/api/v1/auth/totp/verify",
	}
	isTotpPath := false
	for _, path := range totpPaths {
		if r.URL.Path == path {
			isTotpPath = true
			break
		}
	}

	if twoFactor && !isTotpPath {
		r.Response.WriteStatus(403, "TOTP verification required")
		r.Exit()
	}

	r.Middleware.Next()
}

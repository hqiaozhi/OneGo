package auth

import (
	"OneGo/internal/service"
	"OneGo/internal/service/jwt"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func GetUserIdFromContext(ctx context.Context) uint64 {
	claims := getClaimsFromContext(ctx)
	if claims == nil {
		return 0
	}
	return uint64(claims.UserID)
}

func GetTokenFromContext(ctx context.Context) string {
	return ghttp.RequestFromCtx(ctx).GetCtxVar("token").String()
}

func DisableTokenFromContext(ctx context.Context) error {
	token := GetTokenFromContext(ctx)
	if token == "" {
		return nil
	}

	return service.SVC.Jwt.DisableToken(token)
}

func getClaimsFromContext(ctx context.Context) *jwt.Claims {
	header := ghttp.RequestFromCtx(ctx).GetHeader("Authorization")
	if header == "" {
		return nil
	}

	var tokenString string
	if len(header) > 7 && header[:7] == "Bearer " {
		tokenString = header[7:]
	} else {
		return nil
	}

	claims, err := service.SVC.Jwt.ParseAccessToken(tokenString)
	if err != nil {
		return nil
	}
	return claims
}

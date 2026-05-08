package auth

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"OneGo/internal/dao"
)

type RefreshTokenResult struct {
	AccessToken  string `json:"accessToken"`
	AccessExpire int64  `json:"accessExpire"`
}

func (u *Auth) RefreshToken(ctx context.Context) (*RefreshTokenResult, error) {
	r := ghttp.RequestFromCtx(ctx)
	refreshTokenVal, err := r.Session.Get("refreshToken")
	if err != nil || refreshTokenVal.IsEmpty() {
		return nil, errors.New("refresh token not found")
	}
	refreshToken := refreshTokenVal.String()

	jwtService := u.SVC.Jwt
	claims, err := jwtService.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, claims.UserID).One()
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	userID := gconv.Int64(user[dao.Users.Columns().Id])
	username := gconv.String(user[dao.Users.Columns().Username])
	isAdmin := gconv.Bool(user[dao.Users.Columns().IsAdmin])
	twoFactorEnabled := gconv.Bool(user[dao.Users.Columns().TwoFactorEnabled])

	accessToken, newRefreshToken, err := jwtService.GenerateTokenPair(userID, username, isAdmin, twoFactorEnabled)
	if err != nil {
		return nil, err
	}

	_ = r.Session.Set("refreshToken", newRefreshToken)

	return &RefreshTokenResult{
		AccessToken:  accessToken,
		AccessExpire: jwtService.GetAccessExpiresAt(),
	}, nil
}

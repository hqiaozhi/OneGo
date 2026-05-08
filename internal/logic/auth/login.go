package auth

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
	"golang.org/x/crypto/bcrypt"

	"OneGo/internal/dao"
)

type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	AccessExpire int64  `json:"accessExpire"`
	Username     string `json:"username"`
	IsAdmin      bool   `json:"is_admin"`
	IsTOTPNeeded bool   `json:"is_totp_needed"`
}

func (u *Auth) Login(ctx context.Context, username string, password string) (res *LoginResponse, err error) {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Username, username).One()
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户不存在")
	}

	passwordHash := gconv.String(user[dao.Users.Columns().Password])
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
	if err != nil {
		return nil, errors.New("密码错误")
	}

	userID := gconv.Int64(user[dao.Users.Columns().Id])
	isAdmin := gconv.Bool(user[dao.Users.Columns().IsAdmin])
	twoFactorEnabled := gconv.Bool(user[dao.Users.Columns().TwoFactorEnabled])

	jwtService := u.SVC.Jwt
	accessToken, refreshToken, err := jwtService.GenerateTokenPair(userID, username, isAdmin, twoFactorEnabled)
	if err != nil {
		return nil, err
	}

	if !twoFactorEnabled {
		r := ghttp.RequestFromCtx(ctx)
		_ = r.Session.Set("refreshToken", refreshToken)
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		AccessExpire: jwtService.GetAccessExpiresAt(),
		Username:     username,
		IsAdmin:      isAdmin,
		IsTOTPNeeded: twoFactorEnabled,
	}, nil
}

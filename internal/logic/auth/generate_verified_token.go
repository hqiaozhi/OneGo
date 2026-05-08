package auth

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"OneGo/internal/dao"
)

func (u *Auth) GenerateVerifiedToken(ctx context.Context, userId uint64) (string, error) {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", err
	}

	username := gconv.String(user[dao.Users.Columns().Username])
	isAdmin := gconv.Bool(user[dao.Users.Columns().IsAdmin])

	accessToken, refreshToken, err := u.SVC.Jwt.GenerateTokenPair(int64(userId), username, isAdmin, false)
	if err != nil {
		return "", err
	}

	r := ghttp.RequestFromCtx(ctx)
	_ = r.Session.Set("refreshToken", refreshToken)

	return accessToken, nil
}

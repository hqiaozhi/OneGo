package auth

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (u *Auth) Logout(ctx context.Context) error {
	r := ghttp.RequestFromCtx(ctx)
	_ = r.Session.Remove("refreshToken")
	return nil
}

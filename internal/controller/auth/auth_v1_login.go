package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	loginRes, err := c.authLogic.Login(ctx, req.Username, req.Password)
	if err != nil {
		return
	}
	res = &v1.LoginRes{
		AccessToken:  loginRes.AccessToken,
		AccessExpire: loginRes.AccessExpire,
		Username:     loginRes.Username,
		IsAdmin:      loginRes.IsAdmin,
		IsTOTPNeeded: loginRes.IsTOTPNeeded,
	}
	return
}

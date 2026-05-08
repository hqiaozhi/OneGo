package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	_ = DisableTokenFromContext(ctx)
	err = c.authLogic.Logout(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.LogoutRes{}, nil
}

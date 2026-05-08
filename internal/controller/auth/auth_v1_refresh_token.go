package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) RefreshToken(ctx context.Context, req *v1.RefreshTokenReq) (res *v1.RefreshTokenRes, err error) {
	result, err := c.authLogic.RefreshToken(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.RefreshTokenRes{
		AccessToken:  result.AccessToken,
		AccessExpire: result.AccessExpire,
	}, nil
}

package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) EnableTOTP(ctx context.Context, req *v1.EnableTOTPReq) (res *v1.EnableTOTPRes, err error) {
	userId := GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, err
	}

	enabled, err := c.authLogic.EnableTOTP(ctx, userId, req.Code)
	if err != nil {
		return nil, err
	}

	return &v1.EnableTOTPRes{
		Enabled: enabled,
	}, nil
}

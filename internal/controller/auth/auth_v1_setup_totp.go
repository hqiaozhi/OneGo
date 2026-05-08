package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) SetupTOTP(ctx context.Context, req *v1.SetupTOTPReq) (res *v1.SetupTOTPRes, err error) {
	userId := GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, err
	}

	result, err := c.authLogic.SetupTOTP(ctx, userId)
	if err != nil {
		return nil, err
	}

	return &v1.SetupTOTPRes{
		TOTPSecret: result.TOTPSecret,
		QRCodeURL:  result.QRCodeURL,
	}, nil
}

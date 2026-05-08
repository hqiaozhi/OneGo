package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) VerifyTOTP(ctx context.Context, req *v1.VerifyTOTPReq) (res *v1.VerifyTOTPRes, err error) {
	userId := GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, err
	}

	verified, err := c.authLogic.VerifyTOTP(ctx, userId, req.Code)
	if err != nil {
		_ = DisableTokenFromContext(ctx)
		return nil, err
	}

	if !verified {
		_ = DisableTokenFromContext(ctx)
		return &v1.VerifyTOTPRes{
			Verified: false,
		}, nil
	}

	oldToken := GetTokenFromContext(ctx)
	_ = DisableTokenFromContext(ctx)

	newToken, err := c.authLogic.GenerateVerifiedToken(ctx, userId)
	if err != nil {
		return nil, err
	}

	_ = oldToken

	return &v1.VerifyTOTPRes{
		Verified:    true,
		AccessToken: newToken,
	}, nil
}

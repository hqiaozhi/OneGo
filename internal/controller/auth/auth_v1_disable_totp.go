package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
	"OneGo/internal/dao"

	"github.com/gogf/gf/v2/util/gconv"
	"github.com/pquerna/otp/totp"
)

func (c *ControllerV1) DisableTOTP(ctx context.Context, req *v1.DisableTOTPReq) (res *v1.DisableTOTPRes, err error) {
	userId := GetUserIdFromContext(ctx)
	if userId == 0 {
		return &v1.DisableTOTPRes{
			Success: false,
			Message: "用户未登录",
		}, nil
	}

	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return nil, err
	}
	if user == nil {
		return &v1.DisableTOTPRes{
			Success: false,
			Message: "用户不存在",
		}, nil
	}

	secret := gconv.String(user[dao.Users.Columns().TotpSecret])
	if secret == "" {
		return &v1.DisableTOTPRes{
			Success: false,
			Message: "TOTP未设置，无法关闭",
		}, nil
	}

	valid := totp.Validate(req.Code, secret)
	if !valid {
		return &v1.DisableTOTPRes{
			Success: false,
			Message: "TOTP验证码无效",
		}, nil
	}

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Data(map[string]interface{}{
		dao.Users.Columns().TwoFactorEnabled: 0,
	}).Update()
	if err != nil {
		return nil, err
	}

	return &v1.DisableTOTPRes{
		Success: true,
		Message: "双因素认证已关闭",
	}, nil
}

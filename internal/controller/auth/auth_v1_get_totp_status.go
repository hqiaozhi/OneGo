package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"
	"OneGo/internal/dao"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerV1) GetTOTPStatus(ctx context.Context, req *v1.GetTOTPStatusReq) (res *v1.GetTOTPStatusRes, err error) {
	userId := GetUserIdFromContext(ctx)
	if userId == 0 {
		return &v1.GetTOTPStatusRes{
			Enabled: false,
			Message: "用户未登录",
		}, nil
	}

	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return nil, err
	}
	if user == nil {
		return &v1.GetTOTPStatusRes{
			Enabled: false,
			Message: "用户不存在",
		}, nil
	}

	twoFactorEnabled := gconv.Int(user[dao.Users.Columns().TwoFactorEnabled])
	hasSecret := gconv.String(user[dao.Users.Columns().TotpSecret]) != ""

	return &v1.GetTOTPStatusRes{
		Enabled: twoFactorEnabled == 1 && hasSecret,
		Message: "",
	}, nil
}

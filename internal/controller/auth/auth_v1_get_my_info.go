package auth

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) GetMyInfo(ctx context.Context, req *v1.GetMyInfoReq) (res *v1.GetMyInfoRes, err error) {
	userId := GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	info, err := c.authLogic.GetMyInfo(ctx, userId)
	if err != nil {
		return nil, err
	}

	return &v1.GetMyInfoRes{
		Id:               uint(info.Id),
		Username:         info.Username,
		Nickname:         info.Nickname,
		Email:            info.Email,
		IsAdmin:          info.IsAdmin,
		TwoFactorEnabled: info.TwoFactorEnabled,
		CreatedAt:        info.CreatedAt,
	}, nil
}

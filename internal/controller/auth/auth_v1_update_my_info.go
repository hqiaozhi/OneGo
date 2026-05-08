package auth

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/auth/v1"
)

func (c *ControllerV1) UpdateMyInfo(ctx context.Context, req *v1.UpdateMyInfoReq) (res *v1.UpdateMyInfoRes, err error) {
	userId := GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.authLogic.UpdateMyInfo(ctx, userId, req.Nickname, req.Email)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateMyInfoRes{}, nil
}

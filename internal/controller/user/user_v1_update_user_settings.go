package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/user/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) UpdateUserSettings(ctx context.Context, req *v1.UpdateUserSettingsReq) (res *v1.UpdateUserSettingsRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.userLogic.UpdateUserSettings(ctx, int(userId), req.Theme, req.ViewMode)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateUserSettingsRes{}, nil
}

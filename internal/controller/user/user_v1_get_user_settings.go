package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/user/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetUserSettings(ctx context.Context, req *v1.GetUserSettingsReq) (res *v1.GetUserSettingsRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	settings, err := c.userLogic.GetUserSettings(ctx, int(userId))
	if err != nil {
		return nil, err
	}

	return &v1.GetUserSettingsRes{
		Settings: &v1.UserSettings{
			Id:        settings.Id,
			UserId:    settings.UserId,
			Theme:     settings.Theme,
			ViewMode:  settings.ViewMode,
			CreatedAt: settings.CreatedAt,
			UpdatedAt: settings.UpdatedAt,
		},
	}, nil
}

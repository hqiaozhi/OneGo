package user

import (
	"context"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
	"github.com/gogf/gf/v2/frame/g"
)

func (u *User) UpdateUserSettings(ctx context.Context, userId int, theme, viewMode string) error {
	// 检查设置是否存在
	existing, err := dao.UserSettings.Ctx(ctx).Where(dao.UserSettings.Columns().UserId, userId).One()
	if err != nil {
		return err
	}

	data := g.Map{}
	if theme != "" {
		data[dao.UserSettings.Columns().Theme] = theme
	}
	if viewMode != "" {
		data[dao.UserSettings.Columns().ViewMode] = viewMode
	}

	if len(data) == 0 {
		return nil
	}

	if existing == nil {
		// 新建设置
		_, err = dao.UserSettings.Ctx(ctx).Data(&entity.UserSettings{
			UserId:   userId,
			Theme:    theme,
			ViewMode: viewMode,
		}).Insert()
	} else {
		// 更新设置
		_, err = dao.UserSettings.Ctx(ctx).
			Where(dao.UserSettings.Columns().UserId, userId).
			Data(data).
			Update()
	}

	return err
}

package user

import (
	"context"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
)

type UserSettingsInfo struct {
	Id        int    `json:"id"`
	UserId    int    `json:"userId"`
	Theme     string `json:"theme"`
	ViewMode  string `json:"viewMode"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func (u *User) GetUserSettings(ctx context.Context, userId int) (*UserSettingsInfo, error) {
	var settings entity.UserSettings
	err := dao.UserSettings.Ctx(ctx).Where(dao.UserSettings.Columns().UserId, userId).Scan(&settings)
	if err != nil {
		return nil, err
	}

	// 如果设置不存在，返回默认值
	if settings.Id == 0 {
		return &UserSettingsInfo{
			UserId:   userId,
			Theme:    "dark",
			ViewMode: "grid",
		}, nil
	}

	createdAt := ""
	if settings.CreatedAt != nil {
		createdAt = settings.CreatedAt.String()
	}
	updatedAt := ""
	if settings.UpdatedAt != nil {
		updatedAt = settings.UpdatedAt.String()
	}

	return &UserSettingsInfo{
		Id:        settings.Id,
		UserId:    settings.UserId,
		Theme:     settings.Theme,
		ViewMode:  settings.ViewMode,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

package auth

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
)

type UserInfo struct {
	Id               uint64 `dc:"用户ID"`
	Username         string `dc:"用户名"`
	Nickname         string `dc:"昵称"`
	Email            string `dc:"邮箱"`
	IsAdmin          bool   `dc:"是否管理员"`
	TwoFactorEnabled bool   `dc:"是否开启双因素认证"`
	CreatedAt        string `dc:"创建时间"`
}

func (u *Auth) GetMyInfo(ctx context.Context, userId uint64) (*UserInfo, error) {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(gcode.CodeNotFound, "用户不存在")
	}

	var entityUser entity.Users
	if err := gconv.Struct(user, &entityUser); err != nil {
		return nil, err
	}

	return &UserInfo{
		Id:               uint64(entityUser.Id),
		Username:         entityUser.Username,
		Nickname:         entityUser.Nickname,
		Email:            entityUser.Email,
		IsAdmin:          entityUser.IsAdmin == 1,
		TwoFactorEnabled: entityUser.TwoFactorEnabled == 1,
		CreatedAt:        entityUser.CreatedAt.Format("Y-m-d H:i:s"),
	}, nil
}

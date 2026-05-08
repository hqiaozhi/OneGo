package auth

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/internal/dao"
)

func (u *Auth) UpdateMyInfo(ctx context.Context, userId uint64, nickname, email string) error {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return err
	}
	if user == nil {
		return gerror.NewCode(gcode.CodeNotFound, "用户不存在")
	}

	data := make(map[string]interface{})
	if nickname != "" {
		data[dao.Users.Columns().Nickname] = nickname
	}
	if email != "" {
		data[dao.Users.Columns().Email] = email
	}

	if len(data) == 0 {
		return nil
	}

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Data(data).Update()
	return err
}

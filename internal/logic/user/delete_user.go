package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/internal/dao"
)

func (u *User) DeleteUser(ctx context.Context, id uint64) error {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, id).One()
	if err != nil {
		return err
	}
	if user == nil {
		return gerror.NewCode(gcode.CodeNotFound, "用户不存在")
	}

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, id).Delete()
	return err
}

package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/internal/dao"
)

func (u *User) UpdateUserRole(ctx context.Context, id uint64, isAdmin bool) error {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, id).One()
	if err != nil {
		return err
	}
	if user == nil {
		return gerror.NewCode(gcode.CodeNotFound, "用户不存在")
	}

	isAdminValue := 0
	if isAdmin {
		isAdminValue = 1
	}

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, id).Data(map[string]interface{}{
		dao.Users.Columns().IsAdmin: isAdminValue,
	}).Update()
	return err
}

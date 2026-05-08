package auth

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"golang.org/x/crypto/bcrypt"

	"OneGo/internal/dao"
)

func (u *Auth) ChangePassword(ctx context.Context, userId uint64, oldPassword, newPassword string) error {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return err
	}
	if user == nil {
		return gerror.NewCode(gcode.CodeNotFound, "用户不存在")
	}

	passwordHash := gconv.String(user[dao.Users.Columns().Password])
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(oldPassword))
	if err != nil {
		return errors.New("旧密码错误")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Data(map[string]interface{}{
		dao.Users.Columns().Password: string(hashedPassword),
	}).Update()
	return err
}

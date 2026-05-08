package auth

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/crypto/bcrypt"

	"OneGo/internal/dao"
)

func (u *Auth) Register(ctx context.Context, username, password, nickname, email string) (int64, error) {
	existing, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Username, username).One()
	if err != nil {
		return 0, err
	}
	if existing != nil {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "用户名已存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	result, err := dao.Users.Ctx(ctx).Data(map[string]interface{}{
		dao.Users.Columns().Username: username,
		dao.Users.Columns().Password: string(hashedPassword),
		dao.Users.Columns().Nickname: nickname,
		dao.Users.Columns().Email:    email,
		dao.Users.Columns().IsAdmin:  0,
	}).Insert()
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

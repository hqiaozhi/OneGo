package auth

import (
	"context"

	"github.com/pquerna/otp/totp"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"

	"OneGo/internal/dao"
)

func (u *Auth) EnableTOTP(ctx context.Context, userId uint64, code string) (bool, error) {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return false, err
	}
	if user == nil {
		return false, gerror.NewCode(gcode.CodeNotFound, "用户不存在")
	}

	secret := gconv.String(user[dao.Users.Columns().TotpSecret])
	if secret == "" {
		return false, gerror.NewCode(gcode.CodeInvalidParameter, "请先设置TOTP密钥")
	}

	valid := totp.Validate(code, secret)
	if !valid {
		return false, gerror.NewCode(gcode.CodeInvalidParameter, "TOTP验证码无效")
	}

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Data(map[string]interface{}{
		dao.Users.Columns().TwoFactorEnabled: 1,
	}).Update()
	if err != nil {
		return false, err
	}

	return true, nil
}

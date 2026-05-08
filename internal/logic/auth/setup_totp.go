package auth

import (
	"context"

	"github.com/pquerna/otp/totp"

	"github.com/gogf/gf/v2/util/gconv"

	"OneGo/internal/dao"
)

type TOTPSetupResult struct {
	TOTPSecret string `dc:"TOTP密钥"`
	QRCodeURL  string `dc:"二维码URL"`
}

func (u *Auth) SetupTOTP(ctx context.Context, userId uint64) (*TOTPSetupResult, error) {
	user, err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).One()
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, err
	}

	username := gconv.String(user[dao.Users.Columns().Username])

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "OneGo",
		AccountName: username,
	})
	if err != nil {
		return nil, err
	}

	secret := key.Secret()

	_, err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Data(map[string]interface{}{
		dao.Users.Columns().TotpSecret: secret,
	}).Update()
	if err != nil {
		return nil, err
	}

	return &TOTPSetupResult{
		TOTPSecret: secret,
		QRCodeURL:  key.URL(),
	}, nil
}

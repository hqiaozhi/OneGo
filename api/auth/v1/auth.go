package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type RegisterReq struct {
	g.Meta   `path:"auth/register" method:"POST" tags:"Auth" summary:"用户注册"`
	Username string `json:"username" v:"required|length:3,50" dc:"用户名"`
	Password string `json:"password" v:"required|length:6,255" dc:"密码"`
	Nickname string `json:"nickname" v:"length:0,100" dc:"昵称"`
	Email    string `json:"email" v:"email|length:0,100" dc:"邮箱"`
}

type RegisterRes struct {
	UserId int64 `json:"userId" dc:"用户ID"`
}

type LoginReq struct {
	g.Meta    `path:"auth/login" method:"POST" tags:"Auth" summary:"用户登录"`
	Username  string `json:"username" v:"required" dc:"用户名"`
	Password  string `json:"password" v:"required" dc:"密码"`
	TOTPCode  string `json:"totpCode" dc:"TOTP验证码"`
	CaptchaId string `json:"captchaId" dc:"验证码ID"`
	Captcha   string `json:"captcha" dc:"验证码答案"`
}

type LoginRes struct {
	AccessToken  string `json:"accessToken" dc:"访问令牌"`
	AccessExpire int64  `json:"accessExpire" dc:"访问令牌过期时间戳"`
	Username     string `json:"username" dc:"用户名"`
	IsAdmin      bool   `json:"is_admin" dc:"是否管理员"`
	IsTOTPNeeded bool   `json:"is_totp_needed" dc:"是否需要TOTP验证"`
}

type LogoutReq struct {
	g.Meta `path:"auth/logout" method:"POST" tags:"Auth" summary:"退出登录"`
}

type LogoutRes struct{}

type RefreshTokenReq struct {
	g.Meta `path:"auth/refresh-token" method:"POST" tags:"Auth" summary:"刷新Token"`
}

type RefreshTokenRes struct {
	AccessToken  string `json:"accessToken" dc:"新访问令牌"`
	AccessExpire int64  `json:"accessExpire" dc:"访问令牌过期时间戳"`
}

type GetMyInfoReq struct {
	g.Meta `path:"auth/me" method:"GET" tags:"Auth" summary:"获取当前用户信息"`
}

type GetMyInfoRes struct {
	Id               uint   `json:"id" dc:"用户ID"`
	Username         string `json:"username" dc:"用户名"`
	Nickname         string `json:"nickname" dc:"昵称"`
	Email            string `json:"email" dc:"邮箱"`
	IsAdmin          bool   `json:"is_admin" dc:"是否管理员"`
	TwoFactorEnabled bool   `json:"two_factor_enabled" dc:"是否开启双因素认证"`
	CreatedAt        string `json:"created_at" dc:"创建时间"`
}

type UpdateMyInfoReq struct {
	g.Meta   `path:"auth/me" method:"PUT" tags:"Auth" summary:"更新个人信息"`
	Nickname string `json:"nickname" v:"length:0,100" dc:"昵称"`
	Email    string `json:"email" v:"email|length:0,100" dc:"邮箱"`
}

type UpdateMyInfoRes struct{}

type ChangePasswordReq struct {
	g.Meta          `path:"auth/password" method:"PUT" tags:"Auth" summary:"修改密码"`
	OldPassword     string `json:"old_password" v:"required" dc:"旧密码"`
	NewPassword     string `json:"new_password" v:"required|length:6,255" dc:"新密码"`
	ConfirmPassword string `json:"confirm_password" v:"required|same:NewPassword" dc:"确认密码"`
}

type ChangePasswordRes struct{}

type SetupTOTPReq struct {
	g.Meta `path:"auth/totp/setup" method:"POST" tags:"Auth" summary:"设置TOTP密钥"`
}

type SetupTOTPRes struct {
	TOTPSecret string `json:"totpSecret" dc:"TOTP密钥"`
	QRCodeURL  string `json:"qrCodeURL" dc:"二维码URL"`
}

type VerifyTOTPReq struct {
	g.Meta `path:"auth/totp/verify" method:"POST" tags:"Auth" summary:"验证TOTP"`
	Code   string `json:"code" v:"required|length:6,6" dc:"TOTP验证码"`
}

type VerifyTOTPRes struct {
	Verified    bool   `json:"verified" dc:"验证是否成功"`
	AccessToken string `json:"accessToken" dc:"新访问令牌"`
}

type EnableTOTPReq struct {
	g.Meta `path:"auth/totp/enable" method:"POST" tags:"Auth" summary:"开启双因素认证"`
	Code   string `json:"code" v:"required|length:6,6" dc:"TOTP验证码"`
}

type EnableTOTPRes struct {
	Enabled bool `json:"enabled" dc:"是否已开启"`
}

type GetTOTPStatusReq struct {
	g.Meta `path:"auth/totp/status" method:"GET" tags:"Auth" summary:"获取TOTP状态"`
}

type GetTOTPStatusRes struct {
	Enabled bool   `json:"enabled" dc:"是否已开启TOTP"`
	Message string `json:"message" dc:"状态信息"`
}

type DisableTOTPReq struct {
	g.Meta `path:"auth/totp/disable" method:"POST" tags:"Auth" summary:"关闭双因素认证"`
	Code   string `json:"code" v:"required|length:6,6" dc:"TOTP验证码"`
}

type DisableTOTPRes struct {
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"结果信息"`
}

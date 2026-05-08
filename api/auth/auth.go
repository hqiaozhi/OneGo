// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package auth

import (
	"context"

	"OneGo/api/auth/v1"
)

type IAuthV1 interface {
	Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error)
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error)
	RefreshToken(ctx context.Context, req *v1.RefreshTokenReq) (res *v1.RefreshTokenRes, err error)
	GetMyInfo(ctx context.Context, req *v1.GetMyInfoReq) (res *v1.GetMyInfoRes, err error)
	UpdateMyInfo(ctx context.Context, req *v1.UpdateMyInfoReq) (res *v1.UpdateMyInfoRes, err error)
	ChangePassword(ctx context.Context, req *v1.ChangePasswordReq) (res *v1.ChangePasswordRes, err error)
	SetupTOTP(ctx context.Context, req *v1.SetupTOTPReq) (res *v1.SetupTOTPRes, err error)
	VerifyTOTP(ctx context.Context, req *v1.VerifyTOTPReq) (res *v1.VerifyTOTPRes, err error)
	EnableTOTP(ctx context.Context, req *v1.EnableTOTPReq) (res *v1.EnableTOTPRes, err error)
	GetTOTPStatus(ctx context.Context, req *v1.GetTOTPStatusReq) (res *v1.GetTOTPStatusRes, err error)
	DisableTOTP(ctx context.Context, req *v1.DisableTOTPReq) (res *v1.DisableTOTPRes, err error)
}

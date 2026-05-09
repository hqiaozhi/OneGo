// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"OneGo/api/user/v1"
)

type IUserV1 interface {
	GetUsers(ctx context.Context, req *v1.GetUsersReq) (res *v1.GetUsersRes, err error)
	GetUser(ctx context.Context, req *v1.GetUserReq) (res *v1.GetUserRes, err error)
	UpdateUser(ctx context.Context, req *v1.UpdateUserReq) (res *v1.UpdateUserRes, err error)
	DeleteUser(ctx context.Context, req *v1.DeleteUserReq) (res *v1.DeleteUserRes, err error)
	UpdateUserRole(ctx context.Context, req *v1.UpdateUserRoleReq) (res *v1.UpdateUserRoleRes, err error)
	GetUserSettings(ctx context.Context, req *v1.GetUserSettingsReq) (res *v1.GetUserSettingsRes, err error)
	UpdateUserSettings(ctx context.Context, req *v1.UpdateUserSettingsReq) (res *v1.UpdateUserSettingsRes, err error)
}

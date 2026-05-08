package user

import (
	"context"

	v1 "OneGo/api/user/v1"
)

func (c *ControllerV1) UpdateUserRole(ctx context.Context, req *v1.UpdateUserRoleReq) (res *v1.UpdateUserRoleRes, err error) {
	err = c.userLogic.UpdateUserRole(ctx, uint64(req.Id), req.IsAdmin)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateUserRoleRes{}, nil
}

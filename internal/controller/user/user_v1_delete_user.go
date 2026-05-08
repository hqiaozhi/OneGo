package user

import (
	"context"

	v1 "OneGo/api/user/v1"
)

func (c *ControllerV1) DeleteUser(ctx context.Context, req *v1.DeleteUserReq) (res *v1.DeleteUserRes, err error) {
	err = c.userLogic.DeleteUser(ctx, uint64(req.Id))
	if err != nil {
		return nil, err
	}
	return &v1.DeleteUserRes{}, nil
}

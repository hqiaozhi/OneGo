package user

import (
	"context"

	v1 "OneGo/api/user/v1"
)

func (c *ControllerV1) UpdateUser(ctx context.Context, req *v1.UpdateUserReq) (res *v1.UpdateUserRes, err error) {
	err = c.userLogic.UpdateUser(ctx, uint64(req.Id), req.Nickname, req.Email)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateUserRes{}, nil
}

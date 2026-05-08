package user

import (
	"context"

	v1 "OneGo/api/user/v1"
)

func (c *ControllerV1) GetUser(ctx context.Context, req *v1.GetUserReq) (res *v1.GetUserRes, err error) {
	result, err := c.userLogic.GetUser(ctx, uint64(req.Id))
	if err != nil {
		return nil, err
	}

	return &v1.GetUserRes{
		Id:        uint(result.Id),
		Username:  result.Username,
		Nickname:  result.Nickname,
		Email:     result.Email,
		IsAdmin:   result.IsAdmin,
		CreatedAt: result.CreatedAt,
		UpdatedAt: result.UpdatedAt,
	}, nil
}

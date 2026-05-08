package user

import (
	"context"

	v1 "OneGo/api/user/v1"
)

func (c *ControllerV1) GetUsers(ctx context.Context, req *v1.GetUsersReq) (res *v1.GetUsersRes, err error) {
	result, err := c.userLogic.GetUsers(ctx, req.Page, req.PageSize, req.Keyword)
	if err != nil {
		return nil, err
	}

	list := make([]v1.UserItem, len(result.List))
	for i := 0; i < len(result.List); i++ {
		list[i] = v1.UserItem{
			Id:        uint(result.List[i].Id),
			Username:  result.List[i].Username,
			Nickname:  result.List[i].Nickname,
			Email:     result.List[i].Email,
			IsAdmin:   result.List[i].IsAdmin,
			CreatedAt: result.List[i].CreatedAt,
		}
	}

	return &v1.GetUsersRes{
		List:     list,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: req.PageSize,
	}, nil
}

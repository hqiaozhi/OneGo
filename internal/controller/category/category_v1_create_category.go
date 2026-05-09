package category

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/category/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) CreateCategory(ctx context.Context, req *v1.CreateCategoryReq) (res *v1.CreateCategoryRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	id, err := c.categoryLogic.CreateCategory(ctx, int(userId), req.Name, req.ParentId, req.Icon, req.Sort)
	if err != nil {
		return nil, err
	}

	return &v1.CreateCategoryRes{
		Id: int(id),
	}, nil
}

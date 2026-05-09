package category

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/category/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) UpdateCategory(ctx context.Context, req *v1.UpdateCategoryReq) (res *v1.UpdateCategoryRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.categoryLogic.UpdateCategory(ctx, int(userId), req.Id, req.Name, req.ParentId, req.Icon, req.Sort)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateCategoryRes{}, nil
}

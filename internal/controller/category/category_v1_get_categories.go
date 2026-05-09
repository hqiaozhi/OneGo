package category

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/category/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetCategories(ctx context.Context, req *v1.GetCategoriesReq) (res *v1.GetCategoriesRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	list, err := c.categoryLogic.GetCategories(ctx, int(userId))
	if err != nil {
		return nil, err
	}

	res = &v1.GetCategoriesRes{
		List: make([]*v1.Category, 0, len(list)),
	}
	for _, item := range list {
		res.List = append(res.List, &v1.Category{
			Id:        item.Id,
			UserId:    item.UserId,
			Name:      item.Name,
			ParentId:  item.ParentId,
			Icon:      item.Icon,
			Sort:      item.Sort,
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		})
	}
	return res, nil
}

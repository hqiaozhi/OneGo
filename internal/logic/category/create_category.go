package category

import (
	"context"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
	"github.com/gogf/gf/v2/os/gtime"
)

func (c *Category) CreateCategory(ctx context.Context, userId int, name string, parentId int, icon string, sort int) (int64, error) {
	result, err := dao.Categories.Ctx(ctx).Data(&entity.Categories{
		UserId:    userId,
		Name:      name,
		ParentId:  parentId,
		Icon:      icon,
		Sort:      sort,
		CreatedAt: gtime.Now(),
		UpdatedAt: gtime.Now(),
	}).Insert()
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

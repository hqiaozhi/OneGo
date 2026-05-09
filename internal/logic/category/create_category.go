package category

import (
	"context"

	"OneGo/internal/dao"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func (c *Category) CreateCategory(ctx context.Context, userId int, name string, parentId int, icon string, sort int) (int64, error) {
	result, err := dao.Categories.Ctx(ctx).Data(g.Map{
		dao.Categories.Columns().UserId:    userId,
		dao.Categories.Columns().Name:      name,
		dao.Categories.Columns().ParentId:  parentId,
		dao.Categories.Columns().Icon:      icon,
		dao.Categories.Columns().Sort:      sort,
		dao.Categories.Columns().CreatedAt: gtime.Now(),
		dao.Categories.Columns().UpdatedAt: gtime.Now(),
	}).Insert()
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

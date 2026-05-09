package category

import (
	"context"

	"OneGo/internal/dao"
	"github.com/gogf/gf/v2/os/gtime"
)

func (c *Category) UpdateCategory(ctx context.Context, userId int, id int, name string, parentId int, icon string, sort int) error {
	_, err := dao.Categories.Ctx(ctx).
		Where(dao.Categories.Columns().Id, id).
		Where(dao.Categories.Columns().UserId, userId).
		Data(map[string]interface{}{
			dao.Categories.Columns().Name:      name,
			dao.Categories.Columns().ParentId:  parentId,
			dao.Categories.Columns().Icon:      icon,
			dao.Categories.Columns().Sort:      sort,
			dao.Categories.Columns().UpdatedAt: gtime.Now(),
		}).Update()
	return err
}

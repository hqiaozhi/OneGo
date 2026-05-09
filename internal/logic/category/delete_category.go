package category

import (
	"context"

	"OneGo/internal/dao"
)

func (c *Category) DeleteCategory(ctx context.Context, userId int, id int) error {
	_, err := dao.Categories.Ctx(ctx).
		Where(dao.Categories.Columns().Id, id).
		Where(dao.Categories.Columns().UserId, userId).
		Delete()
	return err
}

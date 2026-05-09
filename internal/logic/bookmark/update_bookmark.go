package bookmark

import (
	"context"

	"OneGo/internal/dao"
	"github.com/gogf/gf/v2/os/gtime"
)

func (b *Bookmark) UpdateBookmark(ctx context.Context, userId int, id int, categoryId int, name string, url string, description string, icon string, tags string, isPublic bool, sort int) error {
	isPublicInt := 0
	if isPublic {
		isPublicInt = 1
	}

	_, err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().Id, id).
		Where(dao.Bookmarks.Columns().UserId, userId).
		Data(map[string]interface{}{
			dao.Bookmarks.Columns().CategoryId:  categoryId,
			dao.Bookmarks.Columns().Name:        name,
			dao.Bookmarks.Columns().Url:         url,
			dao.Bookmarks.Columns().Description: description,
			dao.Bookmarks.Columns().Icon:        icon,
			dao.Bookmarks.Columns().Tags:        tags,
			dao.Bookmarks.Columns().IsPublic:    isPublicInt,
			dao.Bookmarks.Columns().Sort:        sort,
			dao.Bookmarks.Columns().UpdatedAt:   gtime.Now(),
		}).Update()
	return err
}

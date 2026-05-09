package bookmark

import (
	"context"

	"OneGo/internal/dao"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func (b *Bookmark) CreateBookmark(ctx context.Context, userId int, categoryId int, name string, url string, description string, icon string, tags string, isPublic bool, sort int) (int64, error) {
	isPublicInt := 0
	if isPublic {
		isPublicInt = 1
	}

	result, err := dao.Bookmarks.Ctx(ctx).Data(g.Map{
		dao.Bookmarks.Columns().UserId:      userId,
		dao.Bookmarks.Columns().CategoryId:  categoryId,
		dao.Bookmarks.Columns().Name:        name,
		dao.Bookmarks.Columns().Url:         url,
		dao.Bookmarks.Columns().Description: description,
		dao.Bookmarks.Columns().Icon:        icon,
		dao.Bookmarks.Columns().Tags:        tags,
		dao.Bookmarks.Columns().VisitCount:  0,
		dao.Bookmarks.Columns().IsPublic:    isPublicInt,
		dao.Bookmarks.Columns().Sort:        sort,
		dao.Bookmarks.Columns().CreatedAt:   gtime.Now(),
		dao.Bookmarks.Columns().UpdatedAt:   gtime.Now(),
	}).Insert()
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

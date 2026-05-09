package bookmark

import (
	"context"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
	"github.com/gogf/gf/v2/os/gtime"
)

func (b *Bookmark) CreateBookmark(ctx context.Context, userId int, categoryId int, name string, url string, description string, icon string, tags string, isPublic bool, sort int) (int64, error) {
	isPublicInt := 0
	if isPublic {
		isPublicInt = 1
	}

	result, err := dao.Bookmarks.Ctx(ctx).Data(&entity.Bookmarks{
		UserId:      userId,
		CategoryId:  categoryId,
		Name:        name,
		Url:         url,
		Description: description,
		Icon:        icon,
		Tags:        tags,
		VisitCount:  0,
		IsPublic:    isPublicInt,
		Sort:        sort,
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}).Insert()
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

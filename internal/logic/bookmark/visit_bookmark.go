package bookmark

import (
	"context"

	"OneGo/internal/dao"
)

func (b *Bookmark) VisitBookmark(ctx context.Context, userId int, id int) error {
	_, err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().Id, id).
		Where(dao.Bookmarks.Columns().UserId, userId).
		Increment(dao.Bookmarks.Columns().VisitCount, 1)
	return err
}

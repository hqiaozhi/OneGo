package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetBookmarks(ctx context.Context, req *v1.GetBookmarksReq) (res *v1.GetBookmarksRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.GetBookmarks(ctx, int(userId), req.CategoryId, req.Keyword, req.Tags, req.IsPublic, req.SortBy, req.SortOrder, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	res = &v1.GetBookmarksRes{
		List:     make([]*v1.Bookmark, 0, len(result.List)),
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}
	for _, item := range result.List {
		res.List = append(res.List, &v1.Bookmark{
			Id:           item.Id,
			UserId:       item.UserId,
			CategoryId:   item.CategoryId,
			CategoryName: item.CategoryName,
			Name:         item.Name,
			Url:          item.Url,
			Description:  item.Description,
			Icon:         item.Icon,
			Tags:         item.Tags,
			VisitCount:   item.VisitCount,
			IsPublic:     item.IsPublic,
			Sort:         item.Sort,
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
		})
	}
	return res, nil
}

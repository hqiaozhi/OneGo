package bookmark

import (
	"context"

	v1 "OneGo/api/bookmark/v1"
)

func (c *ControllerV1) GetPublicBookmarks(ctx context.Context, req *v1.GetPublicBookmarksReq) (res *v1.GetPublicBookmarksRes, err error) {
	result, err := c.bookmarkLogic.GetPublicBookmarks(ctx, req.Keyword, req.Tags, req.SortBy, req.SortOrder, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	res = &v1.GetPublicBookmarksRes{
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

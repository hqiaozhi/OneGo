package category

import (
	"context"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
)

type CategoryInfo struct {
	Id        int    `json:"id"`
	UserId    int    `json:"userId"`
	Name      string `json:"name"`
	ParentId  int    `json:"parentId"`
	Icon      string `json:"icon"`
	Sort      int    `json:"sort"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type GetCategoriesResult struct {
	List     []*CategoryInfo
	Total    int
	Page     int
	PageSize int
}

func (b *Category) GetCategories(ctx context.Context, userId int, page int, pageSize int) (*GetCategoriesResult, error) {
	// 先获取总数
	total, err := dao.Categories.Ctx(ctx).
		Where(dao.Categories.Columns().UserId, userId).
		Count()
	if err != nil {
		return nil, err
	}

	// 获取数据：如果 pageSize >= 10000 就返回全部
	var list []*entity.Categories
	model := dao.Categories.Ctx(ctx).
		Where(dao.Categories.Columns().UserId, userId).
		OrderAsc(dao.Categories.Columns().Sort).
		OrderAsc(dao.Categories.Columns().Id)

	if pageSize < 10000 {
		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}
		offset := (page - 1) * pageSize
		model = model.Offset(offset).Limit(pageSize)
	}
	err = model.Scan(&list)
	if err != nil {
		return nil, err
	}

	result := make([]*CategoryInfo, 0, len(list))
	for _, item := range list {
		createdAt := ""
		if item.CreatedAt != nil {
			createdAt = item.CreatedAt.String()
		}
		updatedAt := ""
		if item.UpdatedAt != nil {
			updatedAt = item.UpdatedAt.String()
		}
		result = append(result, &CategoryInfo{
			Id:        item.Id,
			UserId:    item.UserId,
			Name:      item.Name,
			ParentId:  item.ParentId,
			Icon:      item.Icon,
			Sort:      item.Sort,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		})
	}

	return &GetCategoriesResult{
		List:     result,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetPublicCategories 获取公开书签的分类
func (c *Category) GetPublicCategories(ctx context.Context) ([]*CategoryInfo, error) {
	type CategoryWithBookmarkCount struct {
		entity.Categories
	}
	var list []*CategoryWithBookmarkCount
	err := dao.Categories.Ctx(ctx).
		Distinct().
		Fields("categories.*").
		LeftJoin("bookmarks", "categories.id = bookmarks.category_id").
		Where("bookmarks.is_public", 1).
		WhereGT("categories.id", 0).
		OrderAsc("categories.sort").
		OrderAsc("categories.id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	result := make([]*CategoryInfo, 0, len(list))
	for _, item := range list {
		createdAt := ""
		if item.CreatedAt != nil {
			createdAt = item.CreatedAt.String()
		}
		updatedAt := ""
		if item.UpdatedAt != nil {
			updatedAt = item.UpdatedAt.String()
		}
		result = append(result, &CategoryInfo{
			Id:        item.Id,
			UserId:    item.UserId,
			Name:      item.Name,
			ParentId:  item.ParentId,
			Icon:      item.Icon,
			Sort:      item.Sort,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		})
	}
	return result, nil
}

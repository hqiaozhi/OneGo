package bookmark

import (
	"context"
	"strings"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
	"github.com/gogf/gf/v2/database/gdb"
)

type BookmarkInfo struct {
	Id           int    `json:"id"`
	UserId       int    `json:"userId"`
	CategoryId   int    `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Name         string `json:"name"`
	Url          string `json:"url"`
	Description  string `json:"description"`
	Icon         string `json:"icon"`
	Tags         string `json:"tags"`
	VisitCount   int    `json:"visitCount"`
	IsPublic     bool   `json:"isPublic"`
	Sort         int    `json:"sort"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type GetBookmarksResult struct {
	List     []*BookmarkInfo `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

func (b *Bookmark) GetBookmarks(ctx context.Context, userId int, categoryId int, keyword string, tags string, isPublic bool, sortBy string, sortOrder string, page int, pageSize int) (*GetBookmarksResult, error) {
	model := dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().UserId, userId)

	// 分类筛选
	if categoryId > 0 {
		model = model.Where(dao.Bookmarks.Columns().CategoryId, categoryId)
	}

	// 关键词搜索
	if keyword != "" {
		model = model.Where(func(m *gdb.Model) *gdb.Model {
			return m.WhereLike(dao.Bookmarks.Columns().Name, "%"+keyword+"%").
				WhereOrLike(dao.Bookmarks.Columns().Description, "%"+keyword+"%").
				WhereOrLike(dao.Bookmarks.Columns().Url, "%"+keyword+"%").
				WhereOrLike(dao.Bookmarks.Columns().Tags, "%"+keyword+"%")
		})
	}

	// 标签筛选
	if tags != "" {
		tagList := strings.Split(tags, ",")
		for i, tag := range tagList {
			tagList[i] = strings.TrimSpace(tag)
		}
		if len(tagList) > 0 {
			model = model.Where(func(m *gdb.Model) *gdb.Model {
				for _, tag := range tagList {
					if tag != "" {
						m = m.WhereLike(dao.Bookmarks.Columns().Tags, "%"+tag+"%")
					}
				}
				return m
			})
		}
	}

	// 公开/私有筛选
	if isPublic {
		model = model.Where(dao.Bookmarks.Columns().IsPublic, 1)
	}

	return b.queryBookmarks(model, sortBy, sortOrder, page, pageSize)
}

func (b *Bookmark) GetPublicBookmarks(ctx context.Context, keyword string, tags string, sortBy string, sortOrder string, page int, pageSize int) (*GetBookmarksResult, error) {
	model := dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().IsPublic, 1)

	// 关键词搜索
	if keyword != "" {
		model = model.Where(func(m *gdb.Model) *gdb.Model {
			return m.WhereLike(dao.Bookmarks.Columns().Name, "%"+keyword+"%").
				WhereOrLike(dao.Bookmarks.Columns().Description, "%"+keyword+"%").
				WhereOrLike(dao.Bookmarks.Columns().Url, "%"+keyword+"%").
				WhereOrLike(dao.Bookmarks.Columns().Tags, "%"+keyword+"%")
		})
	}

	// 标签筛选
	if tags != "" {
		tagList := strings.Split(tags, ",")
		for i, tag := range tagList {
			tagList[i] = strings.TrimSpace(tag)
		}
		if len(tagList) > 0 {
			model = model.Where(func(m *gdb.Model) *gdb.Model {
				for _, tag := range tagList {
					if tag != "" {
						m = m.WhereLike(dao.Bookmarks.Columns().Tags, "%"+tag+"%")
					}
				}
				return m
			})
		}
	}

	return b.queryBookmarks(model, sortBy, sortOrder, page, pageSize)
}

func (b *Bookmark) queryBookmarks(model *gdb.Model, sortBy string, sortOrder string, page int, pageSize int) (*GetBookmarksResult, error) {
	// 先获取总数（此时还没有 JOIN，避免 COUNT 语法错误）
	total, err := model.Count()
	if err != nil {
		return nil, err
	}

	// 使用 LEFT JOIN 获取分类名称
	model = model.LeftJoin("categories", "categories.id = bookmarks.category_id").
		Fields(
			"bookmarks.*",
			"categories.name as category_name",
		)

	// 排序
	if sortBy == "" {
		sortBy = "visitCount"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}

	var orderStr string
	switch sortBy {
	case "name":
		orderStr = dao.Bookmarks.Columns().Name
	case "createdAt":
		orderStr = dao.Bookmarks.Columns().CreatedAt
	case "visitCount":
		orderStr = dao.Bookmarks.Columns().VisitCount
	default:
		orderStr = dao.Bookmarks.Columns().VisitCount
	}

	if sortOrder == "desc" {
		model = model.OrderDesc(orderStr)
	} else {
		model = model.OrderAsc(orderStr)
	}
	model = model.OrderDesc(dao.Bookmarks.Columns().Id)

	// 分页
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	model = model.Offset(offset).Limit(pageSize)

	// 查询数据（使用自定义 struct 来接收 join 结果）
	type BookmarkWithCategory struct {
		entity.Bookmarks
		CategoryName string `json:"categoryName" orm:"category_name"`
	}
	var list []*BookmarkWithCategory
	err = model.Scan(&list)
	if err != nil {
		return nil, err
	}

	result := make([]*BookmarkInfo, 0, len(list))
	for _, item := range list {
		createdAt := ""
		if item.CreatedAt != nil {
			createdAt = item.CreatedAt.String()
		}
		updatedAt := ""
		if item.UpdatedAt != nil {
			updatedAt = item.UpdatedAt.String()
		}
		result = append(result, &BookmarkInfo{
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
			IsPublic:     item.IsPublic == 1,
			Sort:         item.Sort,
			CreatedAt:    createdAt,
			UpdatedAt:    updatedAt,
		})
	}

	return &GetBookmarksResult{
		List:     result,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

package bookmark

import (
	"context"
	"fmt"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
	"OneGo/internal/service/favicon"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 批量操作 ==========

type BatchDeleteResult struct {
	DeletedCount int
}

func (b *Bookmark) BatchDelete(ctx context.Context, userId int, ids []int) (*BatchDeleteResult, error) {
	if len(ids) == 0 {
		return &BatchDeleteResult{DeletedCount: 0}, nil
	}

	result, err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().UserId, userId).
		WhereIn(dao.Bookmarks.Columns().Id, ids).
		Delete()
	if err != nil {
		return nil, err
	}

	count, _ := result.RowsAffected()
	return &BatchDeleteResult{DeletedCount: int(count)}, nil
}

type BatchMoveResult struct {
	MovedCount int
}

func (b *Bookmark) BatchMove(ctx context.Context, userId int, ids []int, newCategoryId int) (*BatchMoveResult, error) {
	if len(ids) == 0 {
		return &BatchMoveResult{MovedCount: 0}, nil
	}

	// 验证目标分类是否存在
	if newCategoryId > 0 {
		count, err := dao.Categories.Ctx(ctx).
			Where(dao.Categories.Columns().UserId, userId).
			Where(dao.Categories.Columns().Id, newCategoryId).
			Count()
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, fmt.Errorf("category not found")
		}
	}

	result, err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().UserId, userId).
		WhereIn(dao.Bookmarks.Columns().Id, ids).
		Data(g.Map{
			dao.Bookmarks.Columns().CategoryId: newCategoryId,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	count, _ := result.RowsAffected()
	return &BatchMoveResult{MovedCount: int(count)}, nil
}

type BatchUpdateTagsResult struct {
	UpdatedCount int
}

func (b *Bookmark) BatchUpdateTags(ctx context.Context, userId int, ids []int, tags string) (*BatchUpdateTagsResult, error) {
	if len(ids) == 0 {
		return &BatchUpdateTagsResult{UpdatedCount: 0}, nil
	}

	result, err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().UserId, userId).
		WhereIn(dao.Bookmarks.Columns().Id, ids).
		Data(g.Map{
			dao.Bookmarks.Columns().Tags: tags,
		}).
		Update()
	if err != nil {
		return nil, err
	}

	count, _ := result.RowsAffected()
	return &BatchUpdateTagsResult{UpdatedCount: int(count)}, nil
}

// ========== 图标管理 ==========

type FetchFaviconResult struct {
	Icon string
}

func (b *Bookmark) FetchFavicon(ctx context.Context, userId int, url string) (*FetchFaviconResult, error) {
	faviconService := favicon.New(ctx)
	icon, err := faviconService.FetchFavicon(url)
	if err != nil {
		g.Log().Warningf(ctx, "failed to fetch favicon for %s: %v", url, err)
		return nil, err
	}

	return &FetchFaviconResult{Icon: icon}, nil
}

// ========== 导入导出 ==========

type ExportResult struct {
	Data     string
	Filename string
	Format   string
}

func (b *Bookmark) ExportBookmarks(ctx context.Context, userId int, categoryId int, ids []int, format string) (*ExportResult, error) {
	// 获取需要导出的书签
	model := dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().UserId, userId)
	if categoryId > 0 {
		model = model.Where(dao.Bookmarks.Columns().CategoryId, categoryId)
	}
	if len(ids) > 0 {
		model = model.WhereIn(dao.Bookmarks.Columns().Id, ids)
	}

	var bookmarks []*entity.Bookmarks
	err := model.OrderAsc(dao.Bookmarks.Columns().Sort).OrderAsc(dao.Bookmarks.Columns().Id).Scan(&bookmarks)
	if err != nil {
		return nil, err
	}

	// 转换为导出格式
	var data string
	var filename string

	// 转换为简单格式
	convertedBookmarks := make([]*entityBookmark, 0, len(bookmarks))
	for _, bm := range bookmarks {
		convertedBookmarks = append(convertedBookmarks, &entityBookmark{
			Name:        bm.Name,
			Url:         bm.Url,
			Description: bm.Description,
			Icon:        bm.Icon,
			Tags:        bm.Tags,
		})
	}

	switch format {
	case "json":
		data, err = b.ExportToJSON(convertedBookmarks)
		filename = "bookmarks.json"
	case "yaml":
		data, err = b.ExportToYAML(convertedBookmarks)
		filename = "bookmarks.yaml"
	default:
		data, err = b.ExportToHTML(convertedBookmarks)
		filename = "bookmarks.html"
	}

	if err != nil {
		return nil, err
	}

	return &ExportResult{
		Data:     data,
		Filename: filename,
		Format:   format,
	}, nil
}

type ImportResult struct {
	ImportedCount int
	SkippedCount  int
	Errors        []string
}

func (b *Bookmark) ImportBookmarks(ctx context.Context, userId int, categoryId int, format string, data string) (*ImportResult, error) {
	var bookmarksToImport []*BookmarkInfo
	var err error

	switch format {
	case "json":
		bookmarksToImport, err = b.ImportFromJSON(data)
	case "yaml":
		bookmarksToImport, err = b.ImportFromYAML(data)
	default:
		bookmarksToImport, err = b.ImportFromHTML(data)
	}

	if err != nil {
		return nil, err
	}

	result := &ImportResult{
		ImportedCount: 0,
		SkippedCount:  0,
		Errors:        []string{},
	}

	// 如果没有解析到任何书签，添加调试信息
	if len(bookmarksToImport) == 0 {
		result.Errors = append(result.Errors, fmt.Sprintf("未能解析到任何书签（格式: %s, 数据长度: %d)", format, len(data)))
		return result, nil
	}

	for i, bookmark := range bookmarksToImport {
		// 设置用户ID
		bookmark.UserId = userId

		// 设置分类ID
		if categoryId > 0 {
			bookmark.CategoryId = categoryId
		}

		// 检查URL是否已存在
		existing, err := dao.Bookmarks.Ctx(ctx).
			Where(dao.Bookmarks.Columns().UserId, userId).
			Where(dao.Bookmarks.Columns().Url, bookmark.Url).
			One()
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("bookmark %d: check existing failed: %v", i, err))
			result.SkippedCount++
			continue
		}

		if existing != nil {
			result.SkippedCount++
			continue
		}

		// 创建书签（不设置Id，让数据库自动生成）
		_, err = dao.Bookmarks.Ctx(ctx).Data(g.Map{
			dao.Bookmarks.Columns().UserId:      userId,
			dao.Bookmarks.Columns().CategoryId:  bookmark.CategoryId,
			dao.Bookmarks.Columns().Name:        bookmark.Name,
			dao.Bookmarks.Columns().Url:         bookmark.Url,
			dao.Bookmarks.Columns().Description: bookmark.Description,
			dao.Bookmarks.Columns().Icon:        bookmark.Icon,
			dao.Bookmarks.Columns().Tags:        bookmark.Tags,
			dao.Bookmarks.Columns().IsPublic:    0,
			dao.Bookmarks.Columns().Sort:        i,
		}).Insert()

		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("bookmark %d: insert failed: %v", i, err))
			result.SkippedCount++
		} else {
			result.ImportedCount++
		}
	}

	return result, nil
}

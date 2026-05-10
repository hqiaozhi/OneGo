package bookmark

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
	"OneGo/internal/service/favicon"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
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

func (b *Bookmark) DeleteAll(ctx context.Context, userId int) (*BatchDeleteResult, error) {
	result, err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().UserId, userId).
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

type ScanAllFaviconsResult struct {
	TaskID     string
	IsNewTask  bool
	TotalCount int
}

func (b *Bookmark) ScanAllFavicons(ctx context.Context, userId int, mode string) (*ScanAllFaviconsResult, error) {
	taskManager := GetScanTaskManager()

	// 清理旧任务
	taskManager.CleanupOldTasks()

	// 获取或创建任务
	task, isNewTask := taskManager.GetOrCreateTask(userId)
	if !isNewTask {
		// 已有进行中的任务，直接返回
		return &ScanAllFaviconsResult{
			TaskID:     task.TaskID,
			IsNewTask:  false,
			TotalCount: task.TotalCount,
		}, nil
	}

	// 根据模式获取书签
	var bookmarks []*entity.Bookmarks
	var err error
	if mode == "full" {
		// 全量扫描：获取所有书签
		err = dao.Bookmarks.Ctx(ctx).
			Where(dao.Bookmarks.Columns().UserId, userId).
			Scan(&bookmarks)
	} else {
		// 增量扫描：只获取图标为空的书签
		err = dao.Bookmarks.Ctx(ctx).
			Where(dao.Bookmarks.Columns().UserId, userId).
			Where(dao.Bookmarks.Columns().Icon, "").
			Scan(&bookmarks)
	}
	if err != nil {
		taskManager.UpdateTaskStatus(userId, ScanTaskStatusFailed, err.Error())
		return nil, err
	}

	totalCount := len(bookmarks)
	task.TotalCount = totalCount

	// 异步执行扫描
	go func() {
		const workerCount = 5
		var (
			scannedCount int32
			failedCount  int32
			wg           sync.WaitGroup
		)

		taskManager.UpdateTaskStatus(userId, ScanTaskStatusRunning, "")

		// 创建任务通道
		bookmarkChan := make(chan *entity.Bookmarks, len(bookmarks))
		for _, bookmark := range bookmarks {
			bookmarkChan <- bookmark
		}
		close(bookmarkChan)

		isFullMode := mode == "full"

		// 启动5个工作协程
		for i := 0; i < workerCount; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				faviconService := favicon.New(context.Background())

				for bookmark := range bookmarkChan {
					// 检查是否被取消
					if taskManager.IsCancelled(userId) {
						return
					}

					// 先获取当前的完成数，用于显示进度
					completedCount := int(atomic.LoadInt32(&scannedCount) + atomic.LoadInt32(&failedCount))

					// 更新进度
					taskManager.UpdateTaskProgress(userId, completedCount, bookmark.Url,
						int(atomic.LoadInt32(&scannedCount)), int(atomic.LoadInt32(&failedCount)))

					// 获取favicon
					icon, err := faviconService.FetchFavicon(bookmark.Url)
					if err != nil {
						g.Log().Warningf(context.Background(), "failed to fetch favicon for bookmark %d (%s): %v", bookmark.Id, bookmark.Url, err)

						// 全量扫描模式下，失败时清空图标
						if isFullMode {
							_, updateErr := dao.Bookmarks.Ctx(context.Background()).
								Where(dao.Bookmarks.Columns().Id, bookmark.Id).
								Data(g.Map{
									dao.Bookmarks.Columns().Icon: "",
								}).
								Update()
							if updateErr != nil {
								g.Log().Warningf(context.Background(), "failed to clear icon for bookmark %d: %v", bookmark.Id, updateErr)
							}
						}

						atomic.AddInt32(&failedCount, 1)
						completedCount = int(atomic.LoadInt32(&scannedCount) + atomic.LoadInt32(&failedCount))
						taskManager.UpdateTaskProgress(userId, completedCount, bookmark.Url,
							int(atomic.LoadInt32(&scannedCount)), int(atomic.LoadInt32(&failedCount)))
						continue
					}

					// 更新书签图标
					_, err = dao.Bookmarks.Ctx(context.Background()).
						Where(dao.Bookmarks.Columns().Id, bookmark.Id).
						Data(g.Map{
							dao.Bookmarks.Columns().Icon: icon,
						}).
						Update()
					if err != nil {
						g.Log().Warningf(context.Background(), "failed to update bookmark %d icon: %v", bookmark.Id, err)

						// 全量扫描模式下，更新失败也清空图标
						if isFullMode {
							_, updateErr := dao.Bookmarks.Ctx(context.Background()).
								Where(dao.Bookmarks.Columns().Id, bookmark.Id).
								Data(g.Map{
									dao.Bookmarks.Columns().Icon: "",
								}).
								Update()
							if updateErr != nil {
								g.Log().Warningf(context.Background(), "failed to clear icon for bookmark %d: %v", bookmark.Id, updateErr)
							}
						}

						atomic.AddInt32(&failedCount, 1)
						completedCount = int(atomic.LoadInt32(&scannedCount) + atomic.LoadInt32(&failedCount))
						taskManager.UpdateTaskProgress(userId, completedCount, bookmark.Url,
							int(atomic.LoadInt32(&scannedCount)), int(atomic.LoadInt32(&failedCount)))
						continue
					}

					atomic.AddInt32(&scannedCount, 1)
					completedCount = int(atomic.LoadInt32(&scannedCount) + atomic.LoadInt32(&failedCount))
					taskManager.UpdateTaskProgress(userId, completedCount, bookmark.Url,
						int(atomic.LoadInt32(&scannedCount)), int(atomic.LoadInt32(&failedCount)))
					g.Log().Infof(context.Background(), "successfully fetched favicon for bookmark %d: %s", bookmark.Id, icon)
				}
			}()
		}

		wg.Wait()

		// 检查是否被取消
		if taskManager.IsCancelled(userId) {
			g.Log().Infof(context.Background(), "scan task cancelled for user %d", userId)
			return
		}

		// 最后更新一次进度，确保是100%
		finalScanned := int(atomic.LoadInt32(&scannedCount))
		finalFailed := int(atomic.LoadInt32(&failedCount))
		taskManager.UpdateTaskProgress(userId, totalCount, "", finalScanned, finalFailed)

		taskManager.UpdateTaskStatus(userId, ScanTaskStatusCompleted, "")
		g.Log().Infof(context.Background(), "scan task completed for user %d: total %d, success %d, failed %d",
			userId, totalCount, finalScanned, finalFailed)
	}()

	return &ScanAllFaviconsResult{
		TaskID:     task.TaskID,
		IsNewTask:  true,
		TotalCount: totalCount,
	}, nil
}

// GetScanTaskProgress 获取扫描任务进度
func (b *Bookmark) GetScanTaskProgress(userId int) (*ScanTask, bool) {
	taskManager := GetScanTaskManager()
	return taskManager.GetTask(userId)
}

// CancelScanTask 取消扫描任务
func (b *Bookmark) CancelScanTask(userId int) bool {
	taskManager := GetScanTaskManager()
	return taskManager.CancelTask(userId)
}

// ========== 分类操作辅助函数 ==========

// GetOrCreateCategory 获取或创建分类
func (b *Bookmark) GetOrCreateCategory(ctx context.Context, userId int, categoryName string) (int, error) {
	if categoryName == "" {
		categoryName = "未分类"
	}

	// 先查找是否已存在
	var category entity.Categories
	err := dao.Categories.Ctx(ctx).
		Where(dao.Categories.Columns().UserId, userId).
		Where(dao.Categories.Columns().Name, categoryName).
		Scan(&category)

	if err == nil && category.Id > 0 {
		return category.Id, nil
	}

	// 如果不存在，创建新分类
	// 先获取最大排序值
	var maxSort int
	_ = dao.Categories.Ctx(ctx).
		Where(dao.Categories.Columns().UserId, userId).
		Fields("IFNULL(MAX(sort), 0) as max_sort").
		Scan(&maxSort)

	result, err := dao.Categories.Ctx(ctx).Data(g.Map{
		dao.Categories.Columns().UserId:    userId,
		dao.Categories.Columns().Name:      categoryName,
		dao.Categories.Columns().ParentId:  0,
		dao.Categories.Columns().Sort:      maxSort + 1,
		dao.Categories.Columns().CreatedAt: gtime.Now(),
		dao.Categories.Columns().UpdatedAt: gtime.Now(),
	}).Insert()

	if err != nil {
		return 0, err
	}

	id, _ := result.LastInsertId()
	return int(id), nil
}

// ========== 导入导出 ==========

type ExportResult struct {
	Data     string
	Filename string
	Format   string
}

func (b *Bookmark) ExportBookmarks(ctx context.Context, userId int, categoryId int, ids []int, format string) (*ExportResult, error) {
	// 使用 LEFT JOIN 获取分类名称
	model := dao.Bookmarks.Ctx(ctx).
		LeftJoin("categories", "categories.id = bookmarks.category_id").
		Where(dao.Bookmarks.Columns().UserId, userId)

	if categoryId > 0 {
		model = model.Where(dao.Bookmarks.Columns().CategoryId, categoryId)
	}
	if len(ids) > 0 {
		model = model.WhereIn(dao.Bookmarks.Columns().Id, ids)
	}

	type BookmarkWithCategory struct {
		entity.Bookmarks
		CategoryName string `orm:"category_name"`
	}
	var bookmarks []*BookmarkWithCategory
	err := model.Fields("bookmarks.*", "categories.name as category_name").
		OrderAsc(dao.Bookmarks.Columns().Sort).
		OrderAsc(dao.Bookmarks.Columns().Id).
		Scan(&bookmarks)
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
			Name:         bm.Name,
			Url:          bm.Url,
			Description:  bm.Description,
			Icon:         bm.Icon,
			Tags:         bm.Tags,
			CategoryName: bm.CategoryName,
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

	// 缓存分类ID，避免重复查询
	categoryCache := make(map[string]int)

	for i, bookmark := range bookmarksToImport {
		// 设置用户ID
		bookmark.UserId = userId

		// 确定使用哪个分类
		var targetCategoryId int
		var categoryName string

		// 优先使用用户选择的分类
		if categoryId > 0 {
			targetCategoryId = categoryId
		} else if bookmark.CategoryName != "" {
			// 使用书签自带的分类名称
			categoryName = bookmark.CategoryName
		} else {
			// 没有分类，使用"未分类"
			categoryName = "未分类"
		}

		// 如果需要通过分类名称获取或创建分类
		if targetCategoryId == 0 && categoryName != "" {
			// 先检查缓存
			if cachedId, ok := categoryCache[categoryName]; ok {
				targetCategoryId = cachedId
			} else {
				// 获取或创建分类
				catId, err := b.GetOrCreateCategory(ctx, userId, categoryName)
				if err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("bookmark %d: create category failed: %v", i, err))
					result.SkippedCount++
					continue
				}
				targetCategoryId = catId
				categoryCache[categoryName] = catId
			}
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
			dao.Bookmarks.Columns().CategoryId:  targetCategoryId,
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

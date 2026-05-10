package git

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
	"gopkg.in/yaml.v3"
)

type SyncedBookmark struct {
	Id          int    `json:"id" yaml:"id"`
	CategoryId  int    `json:"categoryId" yaml:"categoryId"`
	Name        string `json:"name" yaml:"name"`
	Url         string `json:"url" yaml:"url"`
	Description string `json:"description" yaml:"description"`
	Icon        string `json:"icon" yaml:"icon"`
	Tags        string `json:"tags" yaml:"tags"`
	VisitCount  int    `json:"visitCount" yaml:"visitCount"`
	IsPublic    int    `json:"isPublic" yaml:"isPublic"`
	Sort        int    `json:"sort" yaml:"sort"`
}

type SyncedCategory struct {
	Id       int               `json:"id" yaml:"id"`
	ParentId int               `json:"parentId" yaml:"parentId"`
	Name     string            `json:"name" yaml:"name"`
	Icon     string            `json:"icon" yaml:"icon"`
	Sort     int               `json:"sort" yaml:"sort"`
	Children []*SyncedCategory `json:"children" yaml:"children"`
}

type SyncedData struct {
	Version    string            `json:"version" yaml:"version"`
	Categories []*SyncedCategory `json:"categories" yaml:"categories"`
	Bookmarks  []*SyncedBookmark `json:"bookmarks" yaml:"bookmarks"`
}

func (git *Git) GetRepoDir(userId int) string {
	workDir := git.cliCmd.String("workspace")
	return filepath.Join(workDir, "repos", fmt.Sprintf("user_%d", userId))
}

func (git *Git) GetBookmarkFilePath(ctx context.Context, userId int) (string, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", err
	}
	if config.Path == "" || config.Path == "/" {
		return "bookmarks.yaml", nil
	}
	// Git 总是使用 / 作为路径分隔符
	path := config.Path
	// 移除开头的 /
	if len(path) > 0 && path[0] == '/' {
		path = path[1:]
	}
	// 移除结尾的 /
	if len(path) > 0 && path[len(path)-1] == '/' {
		path = path[:len(path)-1]
	}
	if path == "" {
		return "bookmarks.yaml", nil
	}
	return path + "/bookmarks.yaml", nil
}

func (git *Git) SerializeBookmarks(ctx context.Context, userId int) (*SyncedData, error) {
	var categories []entity.Categories
	err := dao.Categories.Ctx(ctx).Where(dao.Categories.Columns().UserId, userId).Scan(&categories)
	if err != nil {
		return nil, fmt.Errorf("serialize get categories failed: %w", err)
	}

	var bookmarks []entity.Bookmarks
	err = dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().UserId, userId).Scan(&bookmarks)
	if err != nil {
		return nil, fmt.Errorf("serialize get bookmarks failed: %w", err)
	}

	syncedCategories := make([]*SyncedCategory, 0, len(categories))
	for _, c := range categories {
		syncedCategories = append(syncedCategories, &SyncedCategory{
			Id:       c.Id,
			ParentId: c.ParentId,
			Name:     c.Name,
			Icon:     c.Icon,
			Sort:     c.Sort,
		})
	}

	syncedBookmarks := make([]*SyncedBookmark, 0, len(bookmarks))
	for _, b := range bookmarks {
		syncedBookmarks = append(syncedBookmarks, &SyncedBookmark{
			Id:          b.Id,
			CategoryId:  b.CategoryId,
			Name:        b.Name,
			Url:         b.Url,
			Description: b.Description,
			Icon:        b.Icon,
			Tags:        b.Tags,
			VisitCount:  b.VisitCount,
			IsPublic:    b.IsPublic,
			Sort:        b.Sort,
		})
	}

	return &SyncedData{
		Version:    "1.0",
		Categories: syncedCategories,
		Bookmarks:  syncedBookmarks,
	}, nil
}

func (git *Git) WriteBookmarksToRepo(ctx context.Context, userId int) error {
	data, err := git.SerializeBookmarks(ctx, userId)
	if err != nil {
		return err
	}

	yamlData, err := yaml.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal yaml failed: %w", err)
	}

	filePath, err := git.GetBookmarkFilePath(ctx, userId)
	if err != nil {
		return err
	}

	err = git.WriteFile(ctx, userId, filePath, yamlData)
	if err != nil {
		return fmt.Errorf("write file failed: %w", err)
	}

	g.Log().Infof(ctx, "Bookmarks written to memory for user %d at path: %s", userId, filePath)
	return nil
}

func (git *Git) DeserializeBookmarks(ctx context.Context, userId int, data *SyncedData) error {
	// 清空旧数据
	_, err := dao.Categories.Ctx(ctx).Where(dao.Categories.Columns().UserId, userId).Delete()
	if err != nil {
		return fmt.Errorf("clear categories failed: %w", err)
	}

	_, err = dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().UserId, userId).Delete()
	if err != nil {
		return fmt.Errorf("clear bookmarks failed: %w", err)
	}

	// 第一步：先插入所有分类（ParentId 暂时设为 0），建立原始 ID 和新 ID 的映射
	idMap := make(map[int]int)
	for _, c := range data.Categories {
		originalId := c.Id
		result, err := dao.Categories.Ctx(ctx).Data(map[string]interface{}{
			dao.Categories.Columns().UserId:   userId,
			dao.Categories.Columns().ParentId: 0,
			dao.Categories.Columns().Name:     c.Name,
			dao.Categories.Columns().Icon:     c.Icon,
			dao.Categories.Columns().Sort:     c.Sort,
		}).Insert()
		if err != nil {
			return fmt.Errorf("insert category failed: %w", err)
		}
		newId, _ := result.LastInsertId()
		idMap[originalId] = int(newId)
	}

	// 第二步：更新所有分类的 ParentId
	for _, c := range data.Categories {
		newId := idMap[c.Id]
		newParentId := idMap[c.ParentId]
		if newParentId == 0 {
			newParentId = c.ParentId
		}
		
		_, err := dao.Categories.Ctx(ctx).
			Where(dao.Categories.Columns().Id, newId).
			Data(map[string]interface{}{
				dao.Categories.Columns().ParentId: newParentId,
			}).Update()
		if err != nil {
			return fmt.Errorf("update category parent failed: %w", err)
		}
	}

	// 插入新书签
	for _, b := range data.Bookmarks {
		newCategoryId := idMap[b.CategoryId]
		if newCategoryId == 0 {
			newCategoryId = b.CategoryId
		}

		_, err := dao.Bookmarks.Ctx(ctx).Data(map[string]interface{}{
			dao.Bookmarks.Columns().UserId:      userId,
			dao.Bookmarks.Columns().CategoryId:  newCategoryId,
			dao.Bookmarks.Columns().Name:        b.Name,
			dao.Bookmarks.Columns().Url:         b.Url,
			dao.Bookmarks.Columns().Description: b.Description,
			dao.Bookmarks.Columns().Icon:        b.Icon,
			dao.Bookmarks.Columns().Tags:        b.Tags,
			dao.Bookmarks.Columns().VisitCount:  b.VisitCount,
			dao.Bookmarks.Columns().IsPublic:    b.IsPublic,
			dao.Bookmarks.Columns().Sort:        b.Sort,
		}).Insert()
		if err != nil {
			return fmt.Errorf("insert bookmark failed: %w", err)
		}
	}

	g.Log().Infof(ctx, "Bookmarks imported for user %d: %d categories, %d bookmarks", userId, len(data.Categories), len(data.Bookmarks))
	return nil
}

func (git *Git) ReadBookmarksFromRepo(ctx context.Context, userId int) (*SyncedData, error) {
	filePath, err := git.GetBookmarkFilePath(ctx, userId)
	if err != nil {
		return nil, err
	}

	yamlData, err := git.ReadFile(ctx, userId, filePath)
	if err != nil {
		// 如果在指定路径找不到文件，尝试一下根目录
		if filePath != "bookmarks.yaml" {
			g.Log().Infof(ctx, "Bookmarks not found at %s, trying root directory for user %d", filePath, userId)
			yamlData, err = git.ReadFile(ctx, userId, "bookmarks.yaml")
		}

		// 如果还是找不到，返回空数据
		if err != nil {
			if err.Error() != "" && (err.Error() == "file does not exist" ||
				err.Error() == "entry not found" ||
				err.Error() == "open file failed: file does not exist" ||
				err.Error() == "open file failed: entry not found") {
				g.Log().Infof(ctx, "Bookmarks file not found in repo for user %d", userId)
				return &SyncedData{Version: "1.0"}, nil
			}
			return nil, fmt.Errorf("read file failed: %w", err)
		}
	}

	var data SyncedData
	err = yaml.Unmarshal(yamlData, &data)
	if err != nil {
		// 尝试 JSON 格式
		err = json.Unmarshal(yamlData, &data)
		if err != nil {
			return nil, fmt.Errorf("unmarshal failed: %w", err)
		}
	}

	if data.Version == "" {
		data.Version = "1.0"
	}

	g.Log().Infof(ctx, "Bookmarks read from memory for user %d: %d categories, %d bookmarks", userId, len(data.Categories), len(data.Bookmarks))
	return &data, nil
}

func (git *Git) SyncBookmarksToRepo(ctx context.Context, userId int) error {
	err := git.WriteBookmarksToRepo(ctx, userId)
	if err != nil {
		return err
	}

	filePath, err := git.GetBookmarkFilePath(ctx, userId)
	if err != nil {
		return err
	}

	// 确保添加新文件到 Git
	err = git.Add(ctx, userId, filePath)
	if err != nil {
		return err
	}

	// 如果不是在根目录，也尝试从 Git 中移除旧文件
	if filePath != "bookmarks.yaml" {
		// 检查根目录是否有旧文件，需要从 Git 索引中移除
		if git.Exists(ctx, userId, "bookmarks.yaml") {
			g.Log().Infof(ctx, "Removing old bookmarks.yaml from Git for user %d", userId)
			// 使用 RemoveFromGit 会同时从文件系统和 Git 索引中移除文件
			err = git.RemoveFromGit(ctx, userId, "bookmarks.yaml")
			if err != nil {
				g.Log().Warningf(ctx, "Failed to remove old bookmarks.yaml from git: %v", err)
			}
		}
	}

	return nil
}

func (git *Git) SyncBookmarksFromRepo(ctx context.Context, userId int) error {
	data, err := git.ReadBookmarksFromRepo(ctx, userId)
	if err != nil {
		return err
	}

	if len(data.Categories) == 0 && len(data.Bookmarks) == 0 {
		g.Log().Infof(ctx, "No bookmarks to sync from repo")
		return nil
	}

	return git.DeserializeBookmarks(ctx, userId, data)
}

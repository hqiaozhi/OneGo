package git

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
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

func (git *Git) GetBookmarkFilePath(userId int) string {
	repoDir := git.GetRepoDir(userId)
	return filepath.Join(repoDir, "bookmarks.yaml")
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

	filePath := git.GetBookmarkFilePath(userId)
	fileDir := filepath.Dir(filePath)
	if err := os.MkdirAll(fileDir, 0755); err != nil {
		return fmt.Errorf("create dir failed: %w", err)
	}

	yamlData, err := yaml.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal yaml failed: %w", err)
	}

	err = os.WriteFile(filePath, yamlData, 0644)
	if err != nil {
		return fmt.Errorf("write file failed: %w", err)
	}

	g.Log().Infof(ctx, "Bookmarks written to %s", filePath)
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

	// 插入新分类
	for _, c := range data.Categories {
		category := &entity.Categories{
			UserId:   userId,
			ParentId: c.ParentId,
			Name:     c.Name,
			Icon:     c.Icon,
			Sort:     c.Sort,
		}
		result, err := dao.Categories.Ctx(ctx).Data(category).Insert()
		if err != nil {
			return fmt.Errorf("insert category failed: %w", err)
		}
		newId, _ := result.LastInsertId()
		c.Id = int(newId)
	}

	// 建立 ID 映射
	idMap := make(map[int]int)
	for _, c := range data.Categories {
		idMap[c.Id] = c.Id
	}

	// 插入新书签
	for _, b := range data.Bookmarks {
		newCategoryId := idMap[b.CategoryId]
		if newCategoryId == 0 {
			newCategoryId = b.CategoryId
		}

		bookmark := &entity.Bookmarks{
			UserId:      userId,
			CategoryId:  newCategoryId,
			Name:        b.Name,
			Url:         b.Url,
			Description: b.Description,
			Icon:        b.Icon,
			Tags:        b.Tags,
			VisitCount:  b.VisitCount,
			IsPublic:    b.IsPublic,
			Sort:        b.Sort,
		}
		_, err := dao.Bookmarks.Ctx(ctx).Data(bookmark).Insert()
		if err != nil {
			return fmt.Errorf("insert bookmark failed: %w", err)
		}
	}

	g.Log().Infof(ctx, "Bookmarks imported for user %d: %d categories, %d bookmarks", userId, len(data.Categories), len(data.Bookmarks))
	return nil
}

func (git *Git) ReadBookmarksFromRepo(ctx context.Context, userId int) (*SyncedData, error) {
	filePath := git.GetBookmarkFilePath(userId)
	yamlData, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return &SyncedData{Version: "1.0"}, nil
		}
		return nil, fmt.Errorf("read file failed: %w", err)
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

	g.Log().Infof(ctx, "Bookmarks read from %s: %d categories, %d bookmarks", filePath, len(data.Categories), len(data.Bookmarks))
	return &data, nil
}

func (git *Git) SyncBookmarksToRepo(ctx context.Context, userId int) error {
	err := git.WriteBookmarksToRepo(ctx, userId)
	if err != nil {
		return err
	}

	err = git.Add(ctx, userId, "bookmarks.yaml")
	if err != nil {
		return err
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

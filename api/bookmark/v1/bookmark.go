package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Bookmark struct {
	Id           int    `json:"id" dc:"书签ID"`
	UserId       int    `json:"userId" dc:"用户ID"`
	CategoryId   int    `json:"categoryId" dc:"分类ID"`
	CategoryName string `json:"categoryName" dc:"分类名称"`
	Name         string `json:"name" dc:"书签名称"`
	Url          string `json:"url" dc:"链接地址"`
	Description  string `json:"description" dc:"描述"`
	Icon         string `json:"icon" dc:"图标"`
	Tags         string `json:"tags" dc:"标签"`
	VisitCount   int    `json:"visitCount" dc:"访问次数"`
	IsPublic     bool   `json:"isPublic" dc:"是否公开"`
	Sort         int    `json:"sort" dc:"排序"`
	CreatedAt    string `json:"createdAt" dc:"创建时间"`
	UpdatedAt    string `json:"updatedAt" dc:"更新时间"`
}

type GetBookmarksReq struct {
	g.Meta     `path:"bookmarks" method:"GET" tags:"Bookmark" summary:"获取书签列表"`
	CategoryId int    `json:"categoryId" dc:"分类ID"`
	Keyword    string `json:"keyword" dc:"搜索关键词"`
	Tags       string `json:"tags" dc:"标签筛选，多个标签用逗号分隔"`
	IsPublic   bool   `json:"isPublic" dc:"是否公开"`
	SortBy     string `json:"sortBy" dc:"排序字段：name,createdAt,visitCount"`
	SortOrder  string `json:"sortOrder" dc:"排序方向：asc,desc"`
	Page       int    `json:"page" dc:"页码"`
	PageSize   int    `json:"pageSize" dc:"每页数量"`
}

type GetBookmarksRes struct {
	List     []*Bookmark `json:"list" dc:"书签列表"`
	Total    int         `json:"total" dc:"总数"`
	Page     int         `json:"page" dc:"当前页码"`
	PageSize int         `json:"pageSize" dc:"每页数量"`
}

type GetPublicBookmarksReq struct {
	g.Meta    `path:"bookmarks/public" method:"GET" tags:"Bookmark" summary:"获取公开书签列表"`
	Keyword   string `json:"keyword" dc:"搜索关键词"`
	Tags      string `json:"tags" dc:"标签筛选，多个标签用逗号分隔"`
	SortBy    string `json:"sortBy" dc:"排序字段：name,createdAt,visitCount"`
	SortOrder string `json:"sortOrder" dc:"排序方向：asc,desc"`
	Page      int    `json:"page" dc:"页码"`
	PageSize  int    `json:"pageSize" dc:"每页数量"`
}

type GetPublicBookmarksRes struct {
	List     []*Bookmark `json:"list" dc:"书签列表"`
	Total    int         `json:"total" dc:"总数"`
	Page     int         `json:"page" dc:"当前页码"`
	PageSize int         `json:"pageSize" dc:"每页数量"`
}

type CreateBookmarkReq struct {
	g.Meta      `path:"bookmarks" method:"POST" tags:"Bookmark" summary:"创建书签"`
	CategoryId  int    `json:"categoryId" dc:"分类ID"`
	Name        string `json:"name" v:"required|length:1,255" dc:"书签名称"`
	Url         string `json:"url" v:"required|url" dc:"链接地址"`
	Description string `json:"description" dc:"描述"`
	Icon        string `json:"icon" dc:"图标"`
	Tags        string `json:"tags" dc:"标签"`
	IsPublic    bool   `json:"isPublic" dc:"是否公开"`
	Sort        int    `json:"sort" dc:"排序"`
}

type CreateBookmarkRes struct {
	Id int `json:"id" dc:"书签ID"`
}

type UpdateBookmarkReq struct {
	g.Meta      `path:"bookmarks/{id}" method:"PUT" tags:"Bookmark" summary:"更新书签"`
	Id          int    `json:"id" v:"required" dc:"书签ID"`
	CategoryId  int    `json:"categoryId" dc:"分类ID"`
	Name        string `json:"name" v:"required|length:1,255" dc:"书签名称"`
	Url         string `json:"url" v:"required|url" dc:"链接地址"`
	Description string `json:"description" dc:"描述"`
	Icon        string `json:"icon" dc:"图标"`
	Tags        string `json:"tags" dc:"标签"`
	IsPublic    bool   `json:"isPublic" dc:"是否公开"`
	Sort        int    `json:"sort" dc:"排序"`
}

type UpdateBookmarkRes struct{}

type DeleteBookmarkReq struct {
	g.Meta `path:"bookmarks/{id}" method:"DELETE" tags:"Bookmark" summary:"删除书签"`
	Id     int `json:"id" v:"required" dc:"书签ID"`
}

type DeleteBookmarkRes struct{}

type VisitBookmarkReq struct {
	g.Meta `path:"bookmarks/{id}/visit" method:"POST" tags:"Bookmark" summary:"记录访问"`
	Id     int `json:"id" v:"required" dc:"书签ID"`
}

type VisitBookmarkRes struct{}

// ========== 批量操作 ==========

type BatchDeleteBookmarksReq struct {
	g.Meta `path:"bookmarks/batch/delete" method:"DELETE" tags:"Bookmark" summary:"批量删除书签"`
	Ids    []int `json:"ids" v:"required|length:1,1000" dc:"书签ID列表"`
}

type BatchDeleteBookmarksRes struct {
	DeletedCount int `json:"deletedCount" dc:"删除数量"`
}

type DeleteAllBookmarksReq struct {
	g.Meta `path:"bookmarks/all" method:"DELETE" tags:"Bookmark" summary:"删除所有书签"`
}

type DeleteAllBookmarksRes struct {
	DeletedCount int `json:"deletedCount" dc:"删除数量"`
}

type BatchMoveBookmarksReq struct {
	g.Meta        `path:"bookmarks/batch/move" method:"POST" tags:"Bookmark" summary:"批量移动书签"`
	Ids           []int `json:"ids" v:"required|length:1,1000" dc:"书签ID列表"`
	NewCategoryId int   `json:"newCategoryId" v:"required" dc:"目标分类ID"`
}

type BatchMoveBookmarksRes struct {
	MovedCount int `json:"movedCount" dc:"移动数量"`
}

type BatchUpdateTagsReq struct {
	g.Meta `path:"bookmarks/batch/tags" method:"PUT" tags:"Bookmark" summary:"批量更新标签"`
	Ids    []int  `json:"ids" v:"required|length:1,1000" dc:"书签ID列表"`
	Tags   string `json:"tags" dc:"标签，多个用逗号分隔"`
}

type BatchUpdateTagsRes struct {
	UpdatedCount int `json:"updatedCount" dc:"更新数量"`
}

// ========== 导入导出 ==========

type ExportBookmarksReq struct {
	g.Meta     `path:"bookmarks/export" method:"POST" tags:"Bookmark" summary:"导出书签"`
	CategoryId int    `json:"categoryId" dc:"分类ID，0表示全部"`
	Ids        []int  `json:"ids" dc:"书签ID列表，为空表示导出全部"`
	Format     string `json:"format" dc:"格式：html,json,yaml"`
}

type ExportBookmarksRes struct {
	Data     string `json:"data" dc:"导出数据"`
	Filename string `json:"filename" dc:"文件名"`
	Format   string `json:"format" dc:"格式"`
}

type ImportBookmarksReq struct {
	g.Meta     `path:"bookmarks/import" method:"POST" tags:"Bookmark" summary:"导入书签"`
	CategoryId int    `json:"categoryId" dc:"目标分类ID，0表示自动创建"`
	Format     string `json:"format" dc:"格式：html,json,yaml"`
	Data       string `json:"data" v:"required" dc:"导入数据"`
}

type ImportBookmarksRes struct {
	ImportedCount int      `json:"importedCount" dc:"导入数量"`
	SkippedCount  int      `json:"skippedCount" dc:"跳过数量"`
	Errors        []string `json:"errors" dc:"错误信息"`
}

// ========== 图标管理 ==========

type FetchFaviconReq struct {
	g.Meta `path:"bookmarks/fetch-favicon" method:"POST" tags:"Bookmark" summary:"获取网站favicon"`
	Url    string `json:"url" v:"required|url" dc:"网站地址"`
}

type FetchFaviconRes struct {
	Icon string `json:"icon" dc:"图标URL"`
}

type ScanAllFaviconsReq struct {
	g.Meta `path:"bookmarks/scan-all-favicons" method:"POST" tags:"Bookmark" summary:"扫描全部书签图标"`
	Mode   string `json:"mode" v:"required|in:incremental,full" dc:"扫描模式: incremental(增量,只扫描空图标), full(全量,重新扫描所有)"`
}

type ScanAllFaviconsRes struct {
	TaskID     string `json:"taskId" dc:"任务ID"`
	IsNewTask  bool   `json:"isNewTask" dc:"是否是新任务"`
	TotalCount int    `json:"totalCount" dc:"总书签数"`
}

type GetScanProgressReq struct {
	g.Meta `path:"bookmarks/scan-progress" method:"GET" tags:"Bookmark" summary:"获取扫描进度"`
}

type GetScanProgressRes struct {
	TaskID        string `json:"taskId" dc:"任务ID"`
	Status        string `json:"status" dc:"状态: pending/running/completed/cancelled/failed"`
	TotalCount    int    `json:"totalCount" dc:"总书签数"`
	ScannedCount  int    `json:"scannedCount" dc:"成功扫描数"`
	FailedCount   int    `json:"failedCount" dc:"失败数"`
	CurrentIndex  int    `json:"currentIndex" dc:"当前索引"`
	CurrentURL    string `json:"currentUrl" dc:"当前扫描的URL"`
	Error         string `json:"error,omitempty" dc:"错误信息"`
}

type CancelScanReq struct {
	g.Meta `path:"bookmarks/cancel-scan" method:"POST" tags:"Bookmark" summary:"取消扫描任务"`
}

type CancelScanRes struct {
	Success bool `json:"success" dc:"是否成功取消"`
}

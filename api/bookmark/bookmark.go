// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package bookmark

import (
	"context"

	"OneGo/api/bookmark/v1"
)

type IBookmarkV1 interface {
	GetBookmarks(ctx context.Context, req *v1.GetBookmarksReq) (res *v1.GetBookmarksRes, err error)
	GetPublicBookmarks(ctx context.Context, req *v1.GetPublicBookmarksReq) (res *v1.GetPublicBookmarksRes, err error)
	CreateBookmark(ctx context.Context, req *v1.CreateBookmarkReq) (res *v1.CreateBookmarkRes, err error)
	UpdateBookmark(ctx context.Context, req *v1.UpdateBookmarkReq) (res *v1.UpdateBookmarkRes, err error)
	DeleteBookmark(ctx context.Context, req *v1.DeleteBookmarkReq) (res *v1.DeleteBookmarkRes, err error)
	VisitBookmark(ctx context.Context, req *v1.VisitBookmarkReq) (res *v1.VisitBookmarkRes, err error)
	BatchDeleteBookmarks(ctx context.Context, req *v1.BatchDeleteBookmarksReq) (res *v1.BatchDeleteBookmarksRes, err error)
	DeleteAllBookmarks(ctx context.Context, req *v1.DeleteAllBookmarksReq) (res *v1.DeleteAllBookmarksRes, err error)
	BatchMoveBookmarks(ctx context.Context, req *v1.BatchMoveBookmarksReq) (res *v1.BatchMoveBookmarksRes, err error)
	BatchUpdateTags(ctx context.Context, req *v1.BatchUpdateTagsReq) (res *v1.BatchUpdateTagsRes, err error)
	ExportBookmarks(ctx context.Context, req *v1.ExportBookmarksReq) (res *v1.ExportBookmarksRes, err error)
	ImportBookmarks(ctx context.Context, req *v1.ImportBookmarksReq) (res *v1.ImportBookmarksRes, err error)
	FetchFavicon(ctx context.Context, req *v1.FetchFaviconReq) (res *v1.FetchFaviconRes, err error)
	ScanAllFavicons(ctx context.Context, req *v1.ScanAllFaviconsReq) (res *v1.ScanAllFaviconsRes, err error)
	GetScanProgress(ctx context.Context, req *v1.GetScanProgressReq) (res *v1.GetScanProgressRes, err error)
	CancelScan(ctx context.Context, req *v1.CancelScanReq) (res *v1.CancelScanRes, err error)
}

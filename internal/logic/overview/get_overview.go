package overview

import (
	"context"

	v1 "OneGo/api/overview/v1"
	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
)

func (o *Overview) GetOverview(ctx context.Context, userId int) (*v1.GetOverviewRes, error) {
	// 获取统计数据
	stats, err := o.getOverviewStats(ctx, userId)
	if err != nil {
		return nil, err
	}

	// 获取Git同步状态
	gitStatus, err := o.getGitStatus(ctx, userId)
	if err != nil {
		return nil, err
	}

	// 获取最近书签
	recentBookmarks, err := o.getRecentBookmarks(ctx, userId)
	if err != nil {
		return nil, err
	}

	// 获取热门书签
	popularBookmarks, err := o.getPopularBookmarks(ctx, userId)
	if err != nil {
		return nil, err
	}

	return &v1.GetOverviewRes{
		Stats:            stats,
		GitStatus:        gitStatus,
		RecentBookmarks:  recentBookmarks,
		PopularBookmarks: popularBookmarks,
	}, nil
}

func (o *Overview) getOverviewStats(ctx context.Context, userId int) (*v1.OverviewStats, error) {
	// 用户总数
	totalUsers, err := dao.Users.Ctx(ctx).Count()
	if err != nil {
		return nil, err
	}

	// 书签总数（当前用户）
	totalBookmarks, err := dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().UserId, userId).Count()
	if err != nil {
		return nil, err
	}

	// 分类总数（当前用户）
	totalCategories, err := dao.Categories.Ctx(ctx).Where(dao.Categories.Columns().UserId, userId).Count()
	if err != nil {
		return nil, err
	}

	// 公开书签数（当前用户）
	publicBookmarks, err := dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().UserId, userId).Where(dao.Bookmarks.Columns().IsPublic, 1).Count()
	if err != nil {
		return nil, err
	}

	// 总访问次数（当前用户）
	var bookmarks []entity.Bookmarks
	err = dao.Bookmarks.Ctx(ctx).Where(dao.Bookmarks.Columns().UserId, userId).Scan(&bookmarks)
	if err != nil {
		return nil, err
	}
	totalVisitCount := 0
	for _, b := range bookmarks {
		totalVisitCount += b.VisitCount
	}

	return &v1.OverviewStats{
		TotalUsers:      int(totalUsers),
		TotalBookmarks:  int(totalBookmarks),
		TotalCategories: int(totalCategories),
		PublicBookmarks: int(publicBookmarks),
		TotalVisitCount: totalVisitCount,
	}, nil
}

func (o *Overview) getGitStatus(ctx context.Context, userId int) (*v1.GitStatus, error) {
	// 获取Git同步状态
	status, _ := o.SVC.Git.GetStatus(ctx, userId)

	// 获取最后同步时间
	var config entity.GitConfigs
	var lastSync string
	err := dao.GitConfigs.Ctx(ctx).Where(dao.GitConfigs.Columns().UserId, userId).Scan(&config)
	if err == nil && config.LastSyncAt != nil {
		lastSync = config.LastSyncAt.String()
	}

	synced := status == ""
	return &v1.GitStatus{
		Synced:   synced,
		Status:   status,
		LastSync: lastSync,
	}, nil
}

func (o *Overview) getRecentBookmarks(ctx context.Context, userId int) ([]v1.RecentBookmark, error) {
	var bookmarks []entity.Bookmarks
	err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().UserId, userId).
		OrderDesc(dao.Bookmarks.Columns().CreatedAt).
		Limit(5).
		Scan(&bookmarks)
	if err != nil {
		return nil, err
	}

	result := make([]v1.RecentBookmark, len(bookmarks))
	for i, b := range bookmarks {
		result[i] = v1.RecentBookmark{
			Id:         b.Id,
			Name:       b.Name,
			Url:        b.Url,
			Icon:       b.Icon,
			VisitCount: b.VisitCount,
			CreatedAt:  b.CreatedAt,
		}
	}
	return result, nil
}

func (o *Overview) getPopularBookmarks(ctx context.Context, userId int) ([]v1.RecentBookmark, error) {
	var bookmarks []entity.Bookmarks
	err := dao.Bookmarks.Ctx(ctx).
		Where(dao.Bookmarks.Columns().UserId, userId).
		OrderDesc(dao.Bookmarks.Columns().VisitCount).
		Limit(5).
		Scan(&bookmarks)
	if err != nil {
		return nil, err
	}

	result := make([]v1.RecentBookmark, len(bookmarks))
	for i, b := range bookmarks {
		result[i] = v1.RecentBookmark{
			Id:         b.Id,
			Name:       b.Name,
			Url:        b.Url,
			Icon:       b.Icon,
			VisitCount: b.VisitCount,
			CreatedAt:  b.CreatedAt,
		}
	}
	return result, nil
}

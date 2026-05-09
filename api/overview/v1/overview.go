package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type GetOverviewReq struct {
	g.Meta `path:"overview" method:"GET" tags:"Overview" summary:"获取后台概览信息"`
}

type OverviewStats struct {
	TotalUsers      int `json:"totalUsers" dc:"用户总数"`
	TotalBookmarks  int `json:"totalBookmarks" dc:"书签总数"`
	TotalCategories int `json:"totalCategories" dc:"分类总数"`
	PublicBookmarks int `json:"publicBookmarks" dc:"公开书签数"`
	TotalVisitCount int `json:"totalVisitCount" dc:"总访问次数"`
}

type GitStatus struct {
	Synced   bool   `json:"synced" dc:"是否已同步"`
	Status   string `json:"status" dc:"同步状态"`
	LastSync string `json:"lastSync" dc:"最后同步时间"`
}

type RecentBookmark struct {
	Id         int         `json:"id" dc:"书签ID"`
	Name       string      `json:"name" dc:"书签名称"`
	Url        string      `json:"url" dc:"书签URL"`
	Icon       string      `json:"icon" dc:"书签图标"`
	VisitCount int         `json:"visitCount" dc:"访问次数"`
	CreatedAt  *gtime.Time `json:"createdAt" dc:"创建时间"`
}

type GetOverviewRes struct {
	Stats            *OverviewStats   `json:"stats" dc:"统计数据"`
	GitStatus        *GitStatus       `json:"gitStatus" dc:"Git同步状态"`
	RecentBookmarks  []RecentBookmark `json:"recentBookmarks" dc:"最近书签"`
	PopularBookmarks []RecentBookmark `json:"popularBookmarks" dc:"热门书签"`
}

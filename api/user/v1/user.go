package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GetUsersReq struct {
	g.Meta   `path:"users/" method:"GET" tags:"User" summary:"获取用户列表"`
	Page     int    `json:"page" dc:"页码" df:"1"`
	PageSize int    `json:"page_size" dc:"每页数量" df:"20"`
	Keyword  string `json:"keyword" dc:"搜索关键词"`
}

type GetUsersRes struct {
	List     []UserItem `json:"list" dc:"用户列表"`
	Total    int        `json:"total" dc:"总数"`
	Page     int        `json:"page" dc:"当前页"`
	PageSize int        `json:"page_size" dc:"每页数量"`
}

type UserItem struct {
	Id        uint   `json:"id" dc:"用户ID"`
	Username  string `json:"username" dc:"用户名"`
	Nickname  string `json:"nickname" dc:"昵称"`
	Email     string `json:"email" dc:"邮箱"`
	IsAdmin   bool   `json:"is_admin" dc:"是否管理员"`
	CreatedAt string `json:"created_at" dc:"创建时间"`
}

type GetUserReq struct {
	g.Meta `path:"users/:id" method:"GET" tags:"User" summary:"获取用户详情"`
	Id     uint `dc:"用户ID"`
}

type GetUserRes struct {
	Id        uint   `dc:"用户ID"`
	Username  string `dc:"用户名"`
	Nickname  string `dc:"昵称"`
	Email     string `dc:"邮箱"`
	IsAdmin   bool   `dc:"是否管理员"`
	CreatedAt string `dc:"创建时间"`
	UpdatedAt string `dc:"更新时间"`
}

type UpdateUserReq struct {
	g.Meta   `path:"users/:id" method:"PUT" tags:"User" summary:"更新用户信息"`
	Id       uint   `json:"id" dc:"用户ID"`
	Nickname string `json:"nickname" v:"length:0,100" dc:"昵称"`
	Email    string `json:"email" v:"email|length:0,100" dc:"邮箱"`
}

type UpdateUserRes struct{}

type DeleteUserReq struct {
	g.Meta `path:"users/:id" method:"DELETE" tags:"User" summary:"删除用户"`
	Id     uint `json:"id" dc:"用户ID"`
}

type DeleteUserRes struct{}

type UpdateUserRoleReq struct {
	g.Meta  `path:"users/:id/role" method:"PUT" tags:"User" summary:"修改用户角色"`
	Id      uint `json:"id" dc:"用户ID"`
	IsAdmin bool `json:"is_admin" dc:"是否设置为管理员"`
}

type UpdateUserRoleRes struct{}

type UserSettings struct {
	Id        int    `json:"id" dc:"设置ID"`
	UserId    int    `json:"userId" dc:"用户ID"`
	Theme     string `json:"theme" dc:"主题：dark/light"`
	ViewMode  string `json:"viewMode" dc:"视图模式：grid/list/card"`
	CreatedAt string `json:"createdAt" dc:"创建时间"`
	UpdatedAt string `json:"updatedAt" dc:"更新时间"`
}

type GetUserSettingsReq struct {
	g.Meta `path:"user/settings" method:"GET" tags:"User" summary:"获取用户设置"`
}

type GetUserSettingsRes struct {
	Settings *UserSettings `json:"settings" dc:"用户设置"`
}

type UpdateUserSettingsReq struct {
	g.Meta   `path:"user/settings" method:"PUT" tags:"User" summary:"更新用户设置"`
	Theme    string `json:"theme" dc:"主题：dark/light"`
	ViewMode string `json:"viewMode" dc:"视图模式：grid/list/card"`
}

type UpdateUserSettingsRes struct{}

package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Category struct {
	Id        int    `json:"id" dc:"分类ID"`
	UserId    int    `json:"userId" dc:"用户ID"`
	Name      string `json:"name" dc:"分类名称"`
	ParentId  int    `json:"parentId" dc:"父分类ID"`
	Icon      string `json:"icon" dc:"分类图标"`
	Sort      int    `json:"sort" dc:"排序"`
	CreatedAt string `json:"createdAt" dc:"创建时间"`
	UpdatedAt string `json:"updatedAt" dc:"更新时间"`
}

type GetCategoriesReq struct {
	g.Meta `path:"categories" method:"GET" tags:"Category" summary:"获取分类列表"`
	Page   int `json:"page" dc:"页码"`
	PageSize int `json:"pageSize" dc:"每页数量"`
}

type GetCategoriesRes struct {
	List  []*Category `json:"list" dc:"分类列表"`
	Total int         `json:"total" dc:"总数"`
	Page  int         `json:"page" dc:"当前页码"`
	PageSize int     `json:"pageSize" dc:"每页数量"`
}

type CreateCategoryReq struct {
	g.Meta   `path:"categories" method:"POST" tags:"Category" summary:"创建分类"`
	Name     string `json:"name" v:"required|length:1,100" dc:"分类名称"`
	ParentId int    `json:"parentId" dc:"父分类ID"`
	Icon     string `json:"icon" dc:"分类图标"`
	Sort     int    `json:"sort" dc:"排序"`
}

type CreateCategoryRes struct {
	Id int `json:"id" dc:"分类ID"`
}

type UpdateCategoryReq struct {
	g.Meta   `path:"categories/{id}" method:"PUT" tags:"Category" summary:"更新分类"`
	Id       int    `json:"id" v:"required" dc:"分类ID"`
	Name     string `json:"name" v:"required|length:1,100" dc:"分类名称"`
	ParentId int    `json:"parentId" dc:"父分类ID"`
	Icon     string `json:"icon" dc:"分类图标"`
	Sort     int    `json:"sort" dc:"排序"`
}

type UpdateCategoryRes struct{}

type DeleteCategoryReq struct {
	g.Meta `path:"categories/{id}" method:"DELETE" tags:"Category" summary:"删除分类"`
	Id     int `json:"id" v:"required" dc:"分类ID"`
}

type DeleteCategoryRes struct{}

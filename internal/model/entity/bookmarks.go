// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Bookmarks is the golang structure for table bookmarks.
type Bookmarks struct {
	Id          int         `json:"id"          orm:"id"          description:""` //
	UserId      int         `json:"userId"      orm:"user_id"     description:""` //
	CategoryId  int         `json:"categoryId"  orm:"category_id" description:""` //
	Name        string      `json:"name"        orm:"name"        description:""` //
	Url         string      `json:"url"         orm:"url"         description:""` //
	Description string      `json:"description" orm:"description" description:""` //
	Icon        string      `json:"icon"        orm:"icon"        description:""` //
	Tags        string      `json:"tags"        orm:"tags"        description:""` //
	VisitCount  int         `json:"visitCount"  orm:"visit_count" description:""` //
	IsPublic    int         `json:"isPublic"    orm:"is_public"   description:""` //
	Sort        int         `json:"sort"        orm:"sort"        description:""` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:""` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:""` //
}

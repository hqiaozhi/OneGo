// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Categories is the golang structure for table categories.
type Categories struct {
	Id        int         `json:"id"        orm:"id"         description:""` //
	UserId    int         `json:"userId"    orm:"user_id"    description:""` //
	Name      string      `json:"name"      orm:"name"       description:""` //
	ParentId  int         `json:"parentId"  orm:"parent_id"  description:""` //
	Icon      string      `json:"icon"      orm:"icon"       description:""` //
	Sort      int         `json:"sort"      orm:"sort"       description:""` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:""` //
}

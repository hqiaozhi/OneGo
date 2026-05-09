// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSettings is the golang structure for table user_settings.
type UserSettings struct {
	Id        int         `json:"id"        orm:"id"         description:""` //
	UserId    int         `json:"userId"    orm:"user_id"    description:""` //
	Theme     string      `json:"theme"     orm:"theme"      description:""` //
	ViewMode  string      `json:"viewMode"  orm:"view_mode"  description:""` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:""` //
}

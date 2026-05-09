// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Bookmarks is the golang structure of table bookmarks for DAO operations like Where/Data.
type Bookmarks struct {
	g.Meta      `orm:"table:bookmarks, do:true"`
	Id          any         //
	UserId      any         //
	CategoryId  any         //
	Name        any         //
	Url         any         //
	Description any         //
	Icon        any         //
	Tags        any         //
	VisitCount  any         //
	IsPublic    any         //
	Sort        any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}

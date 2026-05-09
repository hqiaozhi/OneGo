// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BookmarksDao is the data access object for the table bookmarks.
type BookmarksDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  BookmarksColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// BookmarksColumns defines and stores column names for the table bookmarks.
type BookmarksColumns struct {
	Id          string //
	UserId      string //
	CategoryId  string //
	Name        string //
	Url         string //
	Description string //
	Icon        string //
	Tags        string //
	VisitCount  string //
	IsPublic    string //
	Sort        string //
	CreatedAt   string //
	UpdatedAt   string //
}

// bookmarksColumns holds the columns for the table bookmarks.
var bookmarksColumns = BookmarksColumns{
	Id:          "id",
	UserId:      "user_id",
	CategoryId:  "category_id",
	Name:        "name",
	Url:         "url",
	Description: "description",
	Icon:        "icon",
	Tags:        "tags",
	VisitCount:  "visit_count",
	IsPublic:    "is_public",
	Sort:        "sort",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewBookmarksDao creates and returns a new DAO object for table data access.
func NewBookmarksDao(handlers ...gdb.ModelHandler) *BookmarksDao {
	return &BookmarksDao{
		group:    "default",
		table:    "bookmarks",
		columns:  bookmarksColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *BookmarksDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *BookmarksDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *BookmarksDao) Columns() BookmarksColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *BookmarksDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *BookmarksDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *BookmarksDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// GitConfigsDao is the data access object for the table git_configs.
type GitConfigsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  GitConfigsColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// GitConfigsColumns defines and stores column names for the table git_configs.
type GitConfigsColumns struct {
	Id          string //
	UserId      string //
	RepoUrl     string //
	PrivateKey  string //
	PublicKey   string //
	Branch      string //
	Path        string //
	AuthorName  string //
	AuthorEmail string //
	LastSyncAt  string //
	CreatedAt   string //
	UpdatedAt   string //
}

// gitConfigsColumns holds the columns for the table git_configs.
var gitConfigsColumns = GitConfigsColumns{
	Id:          "id",
	UserId:      "user_id",
	RepoUrl:     "repo_url",
	PrivateKey:  "private_key",
	PublicKey:   "public_key",
	Branch:      "branch",
	Path:        "path",
	AuthorName:  "author_name",
	AuthorEmail: "author_email",
	LastSyncAt:  "last_sync_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewGitConfigsDao creates and returns a new DAO object for table data access.
func NewGitConfigsDao(handlers ...gdb.ModelHandler) *GitConfigsDao {
	return &GitConfigsDao{
		group:    "default",
		table:    "git_configs",
		columns:  gitConfigsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *GitConfigsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *GitConfigsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *GitConfigsDao) Columns() GitConfigsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *GitConfigsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *GitConfigsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *GitConfigsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

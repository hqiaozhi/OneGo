package sqlite

import (
	"OneGo/internal/dao"
	"context"
	"fmt"
	"os"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/urfave/cli/v3"
	"golang.org/x/crypto/bcrypt"
)

type SqliteDB interface {
	InitTable(cmd *cli.Command)
}

type Sqlite struct {
	ctx   context.Context
	cmd   *cli.Command
	debug bool
}

func New(ctx context.Context, cmd *cli.Command) SqliteDB {
	workDir := cmd.String("workspace")
	if _, err := os.Stat(workDir); err == nil {
		g.Log().Infof(ctx, "work dir %s exists, skip create", workDir)
	} else {
		g.Log().Infof(ctx, "work dir %s not exists, create", workDir)
		if err := os.MkdirAll(workDir, 0755); err != nil {
			g.Log().Errorf(ctx, "create work dir failed, err: %v", err)
			os.Exit(1)
		}
	}

	err := gdb.AddConfigNode("default", gdb.ConfigNode{
		Link:  fmt.Sprintf("sqlite::@file(%s/OneGo.sqlite3)", workDir),
		Debug: cmd.Bool("debug"),
	})
	if err != nil {
		g.Log().Errorf(ctx, "init sqlite failed, err: %v", err)
	}
	sqlite := &Sqlite{
		ctx:   ctx,
		cmd:   cmd,
		debug: cmd.Bool("debug"),
	}
	return sqlite
}

func (s *Sqlite) InitTable(cmd *cli.Command) {
	db := g.DB("default")

	// 初始化数据库表
	tableSqls := []func() string{
		getUserSql,
		getCategorySql,
		getBookmarkSql,
		getUserSettingsSql,
		getGitConfigSql,
	}
	count := 0
	for _, sqlFunc := range tableSqls {
		_, err := db.Exec(s.ctx, sqlFunc())
		if err != nil {
			g.Log().Warningf(s.ctx, "init table failed, err: %v", err)
		}
		count++
		g.Log().Infof(s.ctx, "init table success, table count: %d", count)
	}

	// 初始化默认用户
	username := cmd.String("username")
	password := cmd.String("password")
	passwordHash, err := HashPassword(password)
	if err != nil {
		g.Log().Warningf(s.ctx, "init password hash failed, err: %v", err)
	}

	existing, err := dao.Users.Ctx(s.ctx).Where(dao.Users.Columns().Username, username).One()
	if err != nil {
		g.Log().Warningf(s.ctx, "check existing user failed, err: %v", err)
	}

	if existing != nil {
		_, err = dao.Users.Ctx(s.ctx).
			Where(dao.Users.Columns().Username, username).
			Data(map[string]interface{}{
				dao.Users.Columns().Password:  passwordHash,
				dao.Users.Columns().UpdatedAt: gtime.Now(),
			}).Update()
		if err != nil {
			g.Log().Warningf(s.ctx, "update default user failed, err: %v", err)
		} else {
			g.Log().Infof(s.ctx, "update default user success, username: %s", username)
		}
	} else {
		_, err = dao.Users.Ctx(s.ctx).Data(map[string]interface{}{
			dao.Users.Columns().Username: username,
			dao.Users.Columns().Password: passwordHash,
			dao.Users.Columns().IsAdmin:  1,
		}).Insert()
		if err != nil {
			g.Log().Warningf(s.ctx, "create default user failed, err: %v", err)
		} else {
			g.Log().Infof(s.ctx, "create default user success, username: %s", username)
		}
	}

}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hashPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	return err == nil
}

package service

import (
	"OneGo/internal/service/git"
	"OneGo/internal/service/jwt"
	"OneGo/internal/service/sqlite"
	"context"

	"github.com/urfave/cli/v3"
)

var SVC = &Service{}

type Service struct {
	Ctx    context.Context
	Cmd    *cli.Command
	Sqlite sqlite.SqliteDB
	Jwt    *jwt.Jwt
	Git    git.GitService
}

func NewService(ctx context.Context, cmd *cli.Command) *Service {
	SVC.Ctx = ctx
	SVC.Cmd = cmd

	SVC.Sqlite = sqlite.New(ctx, cmd)
	SVC.Sqlite.InitTable(cmd)

	SVC.Jwt = jwt.New(ctx, cmd)

	SVC.Git = git.New(ctx, cmd)

	return SVC
}

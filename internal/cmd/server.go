package cmd

import (
	"OneGo/internal/controller/auth"
	"OneGo/internal/controller/bookmark"
	"OneGo/internal/controller/category"
	"OneGo/internal/controller/daily"
	"OneGo/internal/controller/git"
	"OneGo/internal/controller/overview"
	"OneGo/internal/controller/user"
	"OneGo/internal/middleware"
	"OneGo/internal/service"
	"context"

	_ "OneGo/internal/packed"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/urfave/cli/v3"
)

func (m *CMD) runApp(ctx context.Context, cmd *cli.Command) error {
	service.NewService(ctx, cmd)

	// 启动 git 自动同步
	service.SVC.Git.StartAutoSync()

	s := g.Server()
	s.SetAddr(cmd.String("addr"))
	m.SetServer(s)

	if cmd.Bool("swagger") {
		s.SetOpenApiPath("/api.json") // OpenAPI 规范地址
		s.SetSwaggerPath("/swagger")  // SwaggerUI 访问地址
	}

	// 设置静态服务（web）
	// 这里是打包最终的目录
	// 例如命令：gf pack resource/public/html/dist internal/packed/data.go -n packed
	// resource/public/html/dist的最后的目录为dist
	// 需要导入 _ "OneGo/internal/packed" 才能直接使用
	s.SetServerRoot("dist") // 设置后访问 / 即可访问到dist下的静态资源
	// 重写(结合前端的路由和路由模式来设置)
	s.SetRewriteMap(map[string]string{
		"/register":                   "/",
		"/admin":                      "/",
		"/admin/bookmarks":            "/",
		"/admin/categories":           "/",
		"/admin/git":                  "/",
		"/admin/settings/user":        "/",
		"/admin/settings/totp":        "/",
		"/admin/settings/preferences": "/",
	})

	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.CORS,
			middleware.Auth, // 认证中间件
			ghttp.MiddlewareHandlerResponse,
		)
		group.Bind(
			auth.NewV1(),
			user.NewV1(),
			git.NewV1(),
			category.NewV1(),
			bookmark.NewV1(),
			overview.NewV1(),
			daily.NewV1(),
		)
	})

	s.Run()
	return nil
}

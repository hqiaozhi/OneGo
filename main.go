package main

import (
	_ "OneGo/internal/packed"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"OneGo/internal/cmd"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
)

var VERSION string
var COMMIT_ID string

func main() {

	if err := os.Setenv("TZ", "Asia/Shanghai"); err != nil {
		fmt.Fprintf(os.Stderr, "failed to set TZ: %v\n", err)
	}
	g.I18n().SetLanguage("zh-CN")
	err := gtime.SetTimeZone("Asia/Shanghai")
	if err != nil {
		panic(err)
	}

	ctx := gctx.New()
	cli := cmd.New(ctx, VERSION, COMMIT_ID)

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		cli.Shutdown()
		os.Exit(0)
	}()

	if err := cli.App().Run(ctx, os.Args); err != nil {
		panic(err)
	}
}

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/urfave/cli/v3"
)

type CMD struct {
	ctx      context.Context
	Version  string
	CommitID string
	server   *ghttp.Server
}

func New(ctx context.Context, version string, commit_id string) (cmd *CMD) {
	return &CMD{
		ctx:      ctx,
		Version:  version,
		CommitID: commit_id,
	}
}

func (m *CMD) App() *cli.Command {
	return &cli.Command{
		Name:   "OneGo",
		Usage:  "OneGo Server",
		Flags:  m.Flags(),
		Action: m.runRoot,
	}
}

func (m *CMD) Shutdown() {
	if m.server != nil {
		_ = m.server.Shutdown()
	}
}

func (m *CMD) SetServer(s *ghttp.Server) {
	m.server = s
}

func (m *CMD) runRoot(ctx context.Context, cmd *cli.Command) error {
	if err := os.MkdirAll("/var/log/OneGo", 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to create log directory: %v\n", err)
	}

	if err := g.Log().SetPath("/var/log/OneGo/"); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to set log path: %v\n", err)
	}
	g.Log().SetFile("{Y-m-d}.log")
	g.Log().SetLevel(glog.LevelStr("all").GetLevel())

	if cmd.Bool("help") {
		return cli.ShowSubcommandHelp(cmd)
	}

	if cmd.Bool("version") {
		fmt.Println("OneGo - a Interview Hub Server")
		fmt.Printf("Version: %s\n", m.Version)
		fmt.Printf("Commit ID: %s\n", m.CommitID)
		return nil
	}

	if cmd.Bool("debug") {
		err := g.Log().SetLevelStr("debug")
		if err != nil {
			return err
		}
		g.SetDebug(true)
	}

	if err := m.runApp(ctx, cmd); err != nil {
		return err
	}

	return nil
}

package cmd

import (
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
)

func (m *CMD) Flags() []cli.Flag {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	defaultDir := filepath.Join(homeDir, ".OneGo")
	return []cli.Flag{
		&cli.StringFlag{
			Name:  "addr",
			Value: ":8080",
			Usage: "server address（eg :8080 or 0.0.0.0:8080）",
		},
		&cli.StringFlag{
			Name:        "workspace",
			Value:       defaultDir,
			DefaultText: "~/.OneGo",
			Usage:       "workspace directory",
		},
		&cli.BoolFlag{
			Name:        "enroll",
			Value:       false,
			DefaultText: "false",
			Usage:       "enroll mode",
		},
		&cli.BoolFlag{
			Name:        "swagger",
			Value:       true,
			DefaultText: "true",
			Usage:       "swagger mode",
		},
		&cli.StringFlag{
			Name:  "username",
			Value: "admin",
			Usage: "username for default user",
		},
		&cli.StringFlag{
			Name:  "password",
			Value: "admin123",
			Usage: "password for default user",
		},
		&cli.StringFlag{
			Name:  "loglevel",
			Value: "all",
			Usage: "log level for logger",
		},
		&cli.StringFlag{
			Name:  "access-secret",
			Value: "your-access-secret-key",
			Usage: "access secret for auth",
		},
		&cli.StringFlag{
			Name:  "refresh-secret",
			Value: "your-refresh-secret-key",
			Usage: "refresh secret for auth",
		},
		&cli.IntFlag{
			Name:  "access-expire",
			Value: 30,
			Usage: "access expire time in minutes",
		},
		&cli.IntFlag{
			Name:  "refresh-expire",
			Value: 24,
			Usage: "refresh expire time in hours",
		},
		&cli.BoolFlag{
			Name:  "debug",
			Value: false,
			Usage: "debug mode",
		},
		&cli.BoolFlag{
			Name:  "version",
			Value: false,
			Usage: "show version",
		},
	}
}

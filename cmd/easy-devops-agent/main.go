package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Weizl-bc/easy-devops/internal/agent"
	"github.com/Weizl-bc/easy-devops/internal/config"
	"github.com/Weizl-bc/easy-devops/internal/service"
	"github.com/Weizl-bc/easy-devops/internal/version"
)

func main() {
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "version", "-v", "--version":
			fmt.Printf("easy-devops-agent %s (commit=%s build=%s)\n", version.Version, version.Commit, version.BuildTime)
			return
		case "service":
			if len(os.Args) < 3 {
				fmt.Println("用法: easy-devops-agent service <install|uninstall> [--server URL --token TOKEN]")
				os.Exit(1)
			}
			switch os.Args[2] {
			case "install":
				msg, err := service.Install("agent", os.Args[3:])
				if msg != "" {
					fmt.Println(msg)
				}
				if err != nil {
					os.Exit(1)
				}
			case "uninstall":
				msg, err := service.Uninstall("agent")
				if msg != "" {
					fmt.Println(msg)
				}
				if err != nil {
					os.Exit(1)
				}
			default:
				fmt.Fprintf(os.Stderr, "未知操作: %s\n", os.Args[2])
				os.Exit(1)
			}
			return
		}
	}

	cfg := config.DefaultAgentConfig()
	fs := flag.NewFlagSet("easy-devops-agent", flag.ExitOnError)
	fs.StringVar(&cfg.ServerURL, "server", cfg.ServerURL, "中控内网地址 (如 http://10.0.0.10:8080)")
	fs.StringVar(&cfg.Token, "token", cfg.Token, "节点接入 Token")
	fs.StringVar(&cfg.NodeName, "name", cfg.NodeName, "可选上报主机名")
	fs.StringVar(&cfg.WorkDir, "work-dir", cfg.WorkDir, "默认工作目录")
	_ = fs.Parse(os.Args[1:])

	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ch
		log.Println("收到退出信号，Agent 正在关闭...")
		cancel()
	}()
	defer cancel()

	if err := agent.Run(ctx, cfg); err != nil {
		log.Fatalf("Agent 启动失败: %v", err)
	}
}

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
	"github.com/Weizl-bc/easy-devops/internal/server"
	"github.com/Weizl-bc/easy-devops/internal/service"
	"github.com/Weizl-bc/easy-devops/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		runServer(nil)
		return
	}
	sub := os.Args[1]
	switch sub {
	case "server":
		runServer(os.Args[2:])
	case "agent":
		runAgent(os.Args[2:])
	case "service":
		runService(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("easy-devops %s (commit=%s build=%s)\n", version.Version, version.Commit, version.BuildTime)
	case "help", "-h", "--help":
		printUsage()
	default:
		if len(sub) > 0 && sub[0] == '-' {
			runServer(os.Args[1:])
			return
		}
		fmt.Fprintf(os.Stderr, "未知子命令: %s\n\n", sub)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Easy-DevOps - 极轻跨平台运维部署中控

用法:
  easy-devops server [选项]     启动 Web 中控服务（含内嵌前端、API、SQLite、WS Hub）
  easy-devops agent [选项]      以 Agent 模式运行（连接内网中控）
  easy-devops service <install|uninstall> [server|agent] [启动参数...]
  easy-devops version           查看版本信息`)
}

func signalContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ch
		log.Println("收到退出信号，正在优雅关闭...")
		cancel()
	}()
	return ctx, cancel
}

func runServer(args []string) {
	cfg := config.DefaultServerConfig()
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	fs.StringVar(&cfg.Host, "host", cfg.Host, "监听地址")
	fs.IntVar(&cfg.Port, "port", cfg.Port, "监听端口")
	fs.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "数据目录 (SQLite / 日志 / 离线产物)")
	fs.StringVar(&cfg.ExternalURL, "external-url", cfg.ExternalURL, "中控外网地址 (用于 Webhook 示例)")
	fs.StringVar(&cfg.InternalURL, "internal-url", cfg.InternalURL, "中控内网地址 (用于 Agent 接入与内网产物下载)")
	fs.StringVar(&cfg.SecretKey, "secret-key", cfg.SecretKey, "可选主加密密钥 (默认自动生成并持久化)")
	fs.Int64Var(&cfg.MaxUploadMB, "max-upload-mb", cfg.MaxUploadMB, "单文件上传大小上限 (MB)")
	fs.StringVar(&cfg.DBDriver, "db-driver", cfg.DBDriver, "数据库类型: sqlite (默认) | mysql")
	fs.StringVar(&cfg.DBDSN, "db-dsn", cfg.DBDSN, "数据库连接串 (MySQL 支持 Go DSN 或 mysql:// URL)")
	fs.StringVar(&cfg.DBHost, "db-host", cfg.DBHost, "MySQL 主机地址")
	fs.IntVar(&cfg.DBPort, "db-port", cfg.DBPort, "MySQL 端口")
	fs.StringVar(&cfg.DBUser, "db-user", cfg.DBUser, "MySQL 用户名")
	fs.StringVar(&cfg.DBPassword, "db-password", cfg.DBPassword, "MySQL 密码")
	fs.StringVar(&cfg.DBName, "db-name", cfg.DBName, "MySQL 数据库名")
	_ = fs.Parse(args)

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("初始化服务失败: %v", err)
	}
	ctx, cancel := signalContext()
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		log.Fatalf("服务运行错误: %v", err)
	}
}

func runAgent(args []string) {
	cfg := config.DefaultAgentConfig()
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	fs.StringVar(&cfg.ServerURL, "server", cfg.ServerURL, "中控内网地址 (如 http://10.0.0.10:8080)")
	fs.StringVar(&cfg.Token, "token", cfg.Token, "节点接入 Token")
	fs.StringVar(&cfg.NodeName, "name", cfg.NodeName, "可选上报主机名")
	fs.StringVar(&cfg.WorkDir, "work-dir", cfg.WorkDir, "默认工作目录")
	_ = fs.Parse(args)

	ctx, cancel := signalContext()
	defer cancel()
	if err := agent.Run(ctx, cfg); err != nil {
		log.Fatalf("Agent 启动失败: %v", err)
	}
}

func runService(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: easy-devops service <install|uninstall> <server|agent> [启动参数...]")
		os.Exit(1)
	}
	action := args[0]
	role := "server"
	rest := args[1:]
	if len(rest) > 0 && (rest[0] == "server" || rest[0] == "agent") {
		role = rest[0]
		rest = rest[1:]
	}
	switch action {
	case "install":
		svcArgs := append([]string{role}, rest...)
		msg, err := service.Install(role, svcArgs)
		if msg != "" {
			fmt.Println(msg)
		}
		if err != nil {
			os.Exit(1)
		}
	case "uninstall":
		msg, err := service.Uninstall(role)
		if msg != "" {
			fmt.Println(msg)
		}
		if err != nil {
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "未知操作: %s (仅支持 install / uninstall)\n", action)
		os.Exit(1)
	}
}

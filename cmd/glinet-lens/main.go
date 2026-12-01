package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	glinetlens "github.com/YukunChow/glinet-lens"
	"github.com/YukunChow/glinet-lens/internal/api"
	"github.com/YukunChow/glinet-lens/internal/collector"
	"github.com/YukunChow/glinet-lens/internal/store"
)

func main() {
	listenAddr := flag.String("listen", ":8090", "HTTP listen address (e.g. :8090)")
	dbPath := flag.String("db", "glinet-lens.db", "SQLite database file path")
	flag.Parse()

	st, err := store.New(*dbPath)
	if err != nil {
		log.Fatalf("初始化 SQLite 存储失败: %v", err)
	}
	defer st.Close()

	hub := api.NewHub()
	col := collector.NewService(st, hub)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := col.Start(ctx); err != nil {
		log.Fatalf("启动采集引擎失败: %v", err)
	}

	distFS, err := glinetlens.WebDistFS()
	if err != nil {
		log.Printf("提示: 未加载内嵌前端资源 (%v)，仅提供 API 服务", err)
	}

	srv := api.NewServer(st, col, hub, distFS)
	httpServer := &http.Server{
		Addr:              *listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("GL.iNet Lens 已启动 -> http://%s (SQLite: %s)", displayAddr(*listenAddr), *dbPath)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务异常退出: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("正在关闭 GL.iNet Lens...")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutCancel()
	_ = httpServer.Shutdown(shutCtx)
}

// displayAddr turns a listen address like ":8090" into a clickable "127.0.0.1:8090".
func displayAddr(listen string) string {
	if strings.HasPrefix(listen, ":") {
		return "127.0.0.1" + listen
	}
	return listen
}

//go:build !windows

package http

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"rustdesk-api/global"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func Run(g *gin.Engine, addr string) {
	srv := &http.Server{
		Addr:              addr,
		Handler:           g,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			if global.Logger != nil {
				global.Logger.Fatalf("http server listen error: %v", err)
			}
			panic(err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && global.Logger != nil {
		global.Logger.Warnf("http server graceful shutdown error: %v", err)
	}
}

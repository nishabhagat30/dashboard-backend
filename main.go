package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/youorg/event-backend/constants"
	"github.com/youorg/event-backend/databases/sqlops"
	"github.com/youorg/event-backend/logger"
	"github.com/youorg/event-backend/server/fiberserver"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func main() {
	logger.CreateLogger()
	defer func() {
		_ = logger.SLogger.Sync()
		_ = logger.Logger.Sync()
	}()

	var wg sync.WaitGroup

	port := flag.Int("port", constants.PORT, "port to listen on")
	host := flag.String("host", "0.0.0.0", "host to listen on")
	shutdownTimeout := flag.Int("shutdown-timeout", 10, "graceful shutdown timeout in seconds")
	flag.Parse()

	addr := fmt.Sprintf("%s:%d", *host, *port)

	mainCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGHUP)

	// Shutdown handler
	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case <-mainCtx.Done():
		case <-sigCh:
			logger.SLogger.Info("Shutdown signal received")
			cancel()
		case err := <-errCh:
			logger.SLogger.Errorf("Fatal error: %v", err)
			cancel()
		}
	}()

	// Init PostgreSQL
	sqlPool, err := sqlops.InitSQL(mainCtx)
	if err != nil {
		logger.SLogger.Fatalf("SQL init failed: %v", err)
	}
	defer sqlPool.Close()

	// Init Fiber
	fiberApp := fiber.New(fiber.Config{
		ServerHeader: "Event Backend",
		AppName:      "Event Backend v" + constants.VERSION,
		BodyLimit:    50 * 1024 * 1024, // 50 MB (for file uploads)
	})
	fiberserver.ConfigureFiberRouter(fiberApp, errCh)

	// Wrap with HTTP/2 h2c
	mux := http.NewServeMux()
	mux.Handle("/", adaptor.FiberApp(fiberApp))

	handler := h2c.NewHandler(mux, &http2.Server{})
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	// Start HTTP server
	wg.Add(1)
	go func() {
		defer wg.Done()
		logger.SLogger.Infof("Server started on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.SLogger.Errorf("Server error: %v", err)
			errCh <- err
		}
	}()

	// Graceful shutdown
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-mainCtx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(
			context.Background(),
			time.Duration(*shutdownTimeout)*time.Second,
		)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.SLogger.Errorf("Server forced to shutdown: %v", err)
		} else {
			logger.SLogger.Info("Server gracefully exited")
		}
	}()

	wg.Wait()
	logger.SLogger.Info("Exiting")
}

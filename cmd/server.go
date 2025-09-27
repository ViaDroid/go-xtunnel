package cmd

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"go-xtunnel/pkg/config"
	"go-xtunnel/pkg/logger"
	"go-xtunnel/pkg/server"
)

// serverCmd represents the server command
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the tunnel server",
	Long: `Start the tunnel server that accepts incoming connections from clients
and forwards traffic to target services like MySQL, MQ, etc.`,
	Run: runServer,
}

var (
	serverPort     int
	serverHost     string
	serverProtocol string
)

func init() {
	rootCmd.AddCommand(serverCmd)

	serverCmd.Flags().IntVarP(&serverPort, "port", "p", 8080, "Server listening port")
	serverCmd.Flags().StringVarP(&serverHost, "host", "H", "0.0.0.0", "Server listening host")
	serverCmd.Flags().StringVarP(&serverProtocol, "protocol", "P", "http", "Server protocol (http, websocket, ssh)")

	viper.BindPFlag("server.port", serverCmd.Flags().Lookup("port"))
	viper.BindPFlag("server.host", serverCmd.Flags().Lookup("host"))
	viper.BindPFlag("server.protocol", serverCmd.Flags().Lookup("protocol"))
}

func runServer(cmd *cobra.Command, args []string) {
	// Initialize logger
	log := logger.New(viper.GetString("log-level"))

	// Load configuration
	cfg := &config.ServerConfig{
		Host:     viper.GetString("server.host"),
		Port:     viper.GetInt("server.port"),
		Protocol: viper.GetString("server.protocol"),
	}

	log.Info("Starting tunnel server",
		"host", cfg.Host,
		"port", cfg.Port,
		"protocol", cfg.Protocol)

	// Create and start server
	srv := server.NewServer(cfg, log)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start server in goroutine
	go func() {
		if err := srv.Start(ctx); err != nil && err != http.ErrServerClosed {
			log.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	} else {
		log.Info("Server shutdown complete")
	}
}

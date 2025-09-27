package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"go-xtunnel/pkg/client"
	"go-xtunnel/pkg/config"
	"go-xtunnel/pkg/logger"
)

// clientCmd represents the client command
var clientCmd = &cobra.Command{
	Use:   "client",
	Short: "Start the tunnel client",
	Long: `Start the tunnel client that connects to the server and creates
local port forwards to remote services.`,
	Run: runClient,
}

var (
	clientServerURL  string
	clientLocalPort  int
	clientRemotePort int
	clientRemoteHost string
)

func init() {
	rootCmd.AddCommand(clientCmd)

	clientCmd.Flags().StringVarP(&clientServerURL, "server", "s", "ws://localhost:8080", "Server URL")
	clientCmd.Flags().IntVarP(&clientLocalPort, "local-port", "l", 3306, "Local port to listen on")
	clientCmd.Flags().IntVarP(&clientRemotePort, "remote-port", "r", 3306, "Remote port to connect to")
	clientCmd.Flags().StringVarP(&clientRemoteHost, "remote-host", "R", "localhost", "Remote host to connect to")

	viper.BindPFlag("client.server", clientCmd.Flags().Lookup("server"))
	viper.BindPFlag("client.local-port", clientCmd.Flags().Lookup("local-port"))
	viper.BindPFlag("client.remote-port", clientCmd.Flags().Lookup("remote-port"))
	viper.BindPFlag("client.remote-host", clientCmd.Flags().Lookup("remote-host"))
}

func runClient(cmd *cobra.Command, args []string) {
	// Initialize logger
	log := logger.New(viper.GetString("log-level"))

	// Load configuration
	cfg := &config.ClientConfig{
		ServerURL:  viper.GetString("client.server"),
		LocalPort:  viper.GetInt("client.local-port"),
		RemotePort: viper.GetInt("client.remote-port"),
		RemoteHost: viper.GetString("client.remote-host"),
	}

	log.Info("Starting tunnel client",
		"server", cfg.ServerURL,
		"local-port", cfg.LocalPort,
		"remote-host", cfg.RemoteHost,
		"remote-port", cfg.RemotePort)

	// Create and start client
	cli := client.NewClient(cfg, log)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start client in goroutine
	go func() {
		if err := cli.Start(ctx); err != nil {
			log.Error("Client failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down client...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := cli.Shutdown(shutdownCtx); err != nil {
		log.Error("Client forced to shutdown", "error", err)
	} else {
		log.Info("Client shutdown complete")
	}
}

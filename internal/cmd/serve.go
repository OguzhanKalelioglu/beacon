package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/oguzhankalelioglu/beacon/internal/alerter"
	"github.com/oguzhankalelioglu/beacon/internal/server"
	"github.com/oguzhankalelioglu/beacon/internal/store"
	"github.com/spf13/cobra"
)

var (
	serveAddr        string
	serveInterval    int
	serveRunOnce     bool
	serveRunOnceJSON bool
	serveWebhook     string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run the monitoring loop and expose the HTTP status page",
	Long: `Serve starts the monitoring loop and a small HTTP server on the
given address. The status page is at /status, the JSON API at
/api/monitors, and a liveness probe at /api/health.

Examples:
  beacon serve --addr :8080
  beacon serve --addr 127.0.0.1:9000 --interval 15`,
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := defaultStorePath()
		if err != nil {
			return err
		}
		db, err := openStore(path)
		if err != nil {
			return err
		}
		defer db.Close()

		srv := server.New(db, serveAddr, time.Duration(serveInterval)*time.Second)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if serveWebhook != "" {
			srv.SetAlerter(alerter.New(db, serveWebhook))
			fmt.Printf("📣 webhook alerter enabled: %s\n", serveWebhook)
		}
		srv.Start(ctx)

		httpSrv := &http.Server{
			Addr:    serveAddr,
			Handler: srv.Handler(),
		}

		// graceful shutdown on SIGINT/SIGTERM
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigCh
			fmt.Fprintln(os.Stderr, "\nshutting down...")
			cancel()
			_ = httpSrv.Close()
		}()

		fmt.Printf("🚦 beacon serving on http://%s/status  (interval %ds, store %s)\n",
			serveAddr, serveInterval, path)
		if err := httpSrv.ListenAndServe(); err != nil && err.Error() != "http: Server closed" {
			return err
		}
		return nil
	},
}

func init() {
	serveCmd.Flags().StringVar(&serveAddr, "addr", ":8080", "HTTP listen address")
	serveCmd.Flags().IntVar(&serveInterval, "interval", 30, "check interval in seconds")
	serveCmd.Flags().StringVar(&serveWebhook, "webhook", "", "POST state-transition webhooks to this URL")
	_ = store.Open // referenced for build tag stability
	rootCmd.AddCommand(serveCmd)
}

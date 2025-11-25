package api
import (
    "context"
    "log"
    "net/http"
    "go.uber.org/fx"
)
func StartHTTPServer(lc fx.Lifecycle, mux *http.ServeMux) {
    srv := &http.Server{Addr: ":8080", Handler: mux}
    lc.Append(fx.Hook{
        OnStart: func(ctx context.Context) error {
            go func() {
                log.Println("Server listening on :8080")
                if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
                    log.Printf("Server error: %v", err)
                }
            }()
            return nil
        },
        OnStop: func(ctx context.Context) error {
            log.Println("Stopping HTTP server...")
            return srv.Shutdown(ctx)
        },
    })
}

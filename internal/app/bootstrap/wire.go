// internal/app/bootstrap/wire.go
package bootstrap

import (
	"context"
	"dia1/internal/app/factory"
)

func Run(ctx context.Context, cfg Config) error {
	app, err := factory.NewApp(cfg)
	if err != nil {
		return err
	}

	// 1) Migraciones (si corresponde)
	if cfg.Migrations.Enabled {
		if err := migrations.Run(app.DB, cfg.Migrations); err != nil {
			return err
		}
	}

	// 2) Start HTTP server (goroutine)
	go func() {
		_ = app.HTTPServer.ListenAndServe()
	}()

	// 3) Esperar señal de shutdown
	<-ctx.Done()

	// 4) Graceful shutdown ordenado
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	_ = app.HTTPServer.Shutdown(shutdownCtx)

	// 5) Close recursos en orden inverso
	for i := len(app.StopFns) - 1; i >= 0; i-- {
		_ = app.StopFns[i]()
	}
	return nil
}

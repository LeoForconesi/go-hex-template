package factory

import (
	"database/sql"
	"net/http"
)

type App struct {
	HTTPServer *http.Server
	DB         *sql.DB
	Logger     Logger
	StopFns    []func() error
}

func NewApp(cfg Config) (*App, error) {
	logger := NewLogger(cfg.LogLevel)

	db, err := NewMySQL(cfg.DB)
	if err != nil {
		return nil, err
	}

	userRepo := mysql.NewUserRepository(db)
	userUC := usecase.NewUserUsecases(userRepo /* clock, tx, etc */)

	httpServer := httpadapter.NewServer(cfg.HTTP, userUC, logger)

	app := &App{
		HTTPServer: httpServer,
		DB:         db,
		Logger:     logger,
		StopFns: []func() error{
			func() error { return db.Close() },
			func() error { return logger.Sync() },
		},
	}
	return app, nil
}

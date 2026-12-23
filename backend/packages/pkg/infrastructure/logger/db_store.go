package logger

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.uber.org/fx"
	"gorm.io/gorm"

	"pkg/infrastructure/config"
)

const insertAppLogSQL = `
INSERT INTO app_log (level, level_no, message, error, attributes, source, app_env, logged_at)
VALUES ($1, $2, $3, nullif($4, ''), $5::jsonb, nullif($6, ''), nullif($7, ''), $8)`

const purgeAppLogSQL = `DELETE FROM app_log WHERE logged_at < now() - make_interval(days => $1)`

type pgStore struct{ db *gorm.DB }

func (s pgStore) insert(ctx context.Context, batch []Entry) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, e := range batch {
			if err := tx.Exec(insertAppLogSQL, e.Level, e.LevelNo, e.Message, e.Error,
				string(e.Attributes), e.Source, e.Env, e.Time).Error; err != nil {
				return fmt.Errorf("insert app_log: %w", err)
			}
		}
		return nil
	})
}

func (s pgStore) purge(ctx context.Context, days int) (int64, error) {
	res := s.db.WithContext(ctx).Exec(purgeAppLogSQL, days)
	if res.Error != nil {
		return 0, fmt.Errorf("purge app_log: %w", res.Error)
	}
	return res.RowsAffected, nil
}

// NewWithDB builds the application logger: console + daily file as before,
// plus every record at or above LOG_DB_LEVEL saved to the app_log table.
// It also becomes the slog default, so slog.Error(...) and log.Printf(...)
// calls elsewhere in the app end up in the same places.
func NewWithDB(lc fx.Lifecycle, cfg *config.Config, db *gorm.DB) Logger {
	base := newBaseHandler(cfg, openOutput(cfg))

	if cfg == nil || !cfg.LogDBEnabled || db == nil {
		l := &sloglogger{logger: slog.New(base)}
		slog.SetDefault(l.logger)
		return l
	}

	store := pgStore{db: db}
	writer := newDBWriter(store.insert, 0, 0, 0)
	dbh := newDBHandler(writer.Enqueue, parseLevel(cfg.LogDBLevel), cfg.AppEnv)
	l := &sloglogger{logger: slog.New(fanoutHandler{base, dbh})}
	slog.SetDefault(l.logger)

	purgeCtx, stopPurge := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			if cfg.LogDBRetentionDays > 0 {
				go runPurge(purgeCtx, store, l, cfg.LogDBRetentionDays)
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			stopPurge()
			if err := writer.Close(ctx); err != nil {
				return fmt.Errorf("flush logs to database: %w", err)
			}
			return nil
		},
	})
	return l
}

func runPurge(ctx context.Context, store pgStore, l Logger, days int) {
	purge := func() {
		pctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		n, err := store.purge(pctx, days)
		if err != nil {
			if ctx.Err() == nil {
				l.Warn("app_log purge failed", "error", err)
			}
			return
		}
		if n > 0 {
			l.Debug("app_log purged", "deleted", n, "older_than_days", days)
		}
	}
	purge()
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			purge()
		}
	}
}

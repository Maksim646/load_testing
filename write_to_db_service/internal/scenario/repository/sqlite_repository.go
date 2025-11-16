package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/opentracing/opentracing-go"

	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	"github.com/Maksim646/load_test/write_to_db_service/internal/models"
	//_ "github.com/mattn/go-sqlite3"
)

type sqliteRepository struct {
	log logger.Logger
	cfg *config.Config
	db  *sql.DB
}

func NewSqliteRepository(log logger.Logger, cfg *config.Config, db *sql.DB) *sqliteRepository {
	return &sqliteRepository{log: log, cfg: cfg, db: db}
}

func (r *sqliteRepository) SaveRequest(ctx context.Context, request models.Request) (*models.Request, error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sqliteRepository.CreateRequest")
	defer span.Finish()

	headersJSON, err := json.Marshal(request.Headers)
	if err != nil {
		return nil, err
	}

	query := `INSERT INTO requests (session_id, url, headers, method, body, created_at)
              VALUES (?, ?, ?, ?, ?, ?)`

	_, err = r.db.ExecContext(ctx, query,
		request.SessionID,
		request.Url,
		headersJSON,
		request.Method,
		request.Body,
		request.Timestamp,
	)
	if err != nil {
		span.LogKV("error", err.Error())
		r.log.Errorf("failed to insert request: %v", err)
		return nil, err
	}

	fmt.Println("Записал: ", time.Now().Format("2006-01-02 15:04:05.999999999"))
	return &request, err
}

func (r *sqliteRepository) SaveRequestsBatch(ctx context.Context, requests []models.Request) error {
	span, ctx := opentracing.StartSpanFromContext(ctx, "sqliteRepository.SaveRequestsBatch")
	defer span.Finish()

	query := `INSERT INTO requests (session_id, url, headers, method, body, created_at) VALUES `
	values := []interface{}{}
	placeholders := []string{}

	for _, req := range requests {
		headersJSON, err := json.Marshal(req.Headers)
		if err != nil {
			return err
		}

		placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?)")
		values = append(values,
			req.SessionID,
			req.Url,
			headersJSON,
			req.Method,
			req.Body,
			req.Timestamp,
		)
	}

	query += strings.Join(placeholders, ", ")

	_, err := r.db.ExecContext(ctx, query, values...)
	if err != nil {
		span.LogKV("error", err.Error())
		r.log.Errorf("failed to batch insert requests: %v", err)
		return err
	}

	fmt.Printf("Записал батч из %d запросов: %s\n", len(requests), time.Now().Format("2006-01-02 15:04:05.999"))
	return nil
}

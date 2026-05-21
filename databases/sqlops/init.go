package sqlops

import (
	"context"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/youorg/event-backend/constants"
	"github.com/youorg/event-backend/internal/gen/db"
	l "github.com/youorg/event-backend/logger"
	"github.com/youorg/event-backend/utils"
)

var Queries *db.Queries

func InitSQL(ctx context.Context) (*pgxpool.Pool, error) {
	username, password, _, _, _, _, parsedURL, err := utils.ParseSQLString(constants.DATABASE_URL)
	if err != nil {
		l.SLogger.Errorf("Could not parse DATABASE_URL: %v", err)
		return nil, err
	}

	if username == "" && password == "" {
		username = constants.DB_USERNAME
		password = constants.DB_PASSWORD
		parsedURL.User = url.UserPassword(username, password)
	}

	l.SLogger.Debugf("Connecting to: %s", parsedURL.String())

	poolConfig, err := pgxpool.ParseConfig(parsedURL.String())
	if err != nil {
		l.SLogger.Errorf("Could not build pool config: %v", err)
		return nil, err
	}
	poolConfig.MaxConns = int32(constants.MAX_DB_CONNECTIONS)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		l.SLogger.Errorf("Could not create connection pool: %v", err)
		return nil, err
	}

	if err = pool.Ping(ctx); err != nil {
		l.SLogger.Errorf("Could not ping database: %v", err)
		return nil, err
	}

	Queries = db.New(pool)
	l.SLogger.Info("Database connected successfully")
	return pool, nil
}

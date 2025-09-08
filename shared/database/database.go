package database

import (
	"context"
	"fmt"

	"scrapuncle/ent"
	"scrapuncle/shared/config"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

type Database struct {
	Client *ent.Client
}

func NewDatabase(cfg *config.Config) (*Database, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	drv, err := sql.Open(dialect.Postgres, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed opening connection to postgres: %v", err)
	}

	client := ent.NewClient(ent.Driver(drv))

	// Run the auto migration tool
	if err := client.Schema.Create(context.Background()); err != nil {
		logrus.Errorf("failed creating schema resources: %v", err)
		return nil, err
	}

	logrus.Info("Database connection established successfully")
	return &Database{Client: client}, nil
}

func (db *Database) Close() error {
	return db.Client.Close()
}

func (db *Database) Ping(ctx context.Context) error {
	return db.Client.Schema.Create(ctx)
}
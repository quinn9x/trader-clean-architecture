package app

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	strategiesHTTP "github.com/quinn9x/trader-monorepo/internal/adapters/http/strategies"
	mongoAdapters "github.com/quinn9x/trader-monorepo/internal/adapters/mongo"
	"github.com/quinn9x/trader-monorepo/internal/config"
	strategiesUC "github.com/quinn9x/trader-monorepo/internal/usecases/strategies"
)

type Application interface {
	Run(ctx context.Context) error
}

type application struct {
	cfg        *config.Config
	httpRouter *gin.Engine
}

func NewApplication(ctx context.Context) (Application, error) {
	cfg, err := config.GetConfig()
	if err != nil {
		return nil, err
	}

	app := &application{
		cfg:        cfg,
		httpRouter: gin.Default(),
	}

	// Configure and connect to MongoDB:
	mongoOpts := options.
		Client().
		SetAppName(cfg.MongoConfig.AppName).
		ApplyURI(cfg.MongoConfig.GetConnectionURI()).
		SetMinPoolSize(uint64(cfg.MongoConfig.MinPoolSize)).
		SetMaxPoolSize(uint64(cfg.MongoConfig.MaxPoolSize))

	mongoClient, err := mongo.Connect(mongoOpts)
	if err != nil {
		return nil, fmt.Errorf("error connecting to mongo: %w", err)
	}

	if err = mongoClient.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("error getting ping from mongo: %w", err)
	}

	// Connect to 'trader-db' and get its collections:
	mongoDB := mongoClient.Database(cfg.MongoConfig.Database)
	strategiesColl := mongoDB.Collection("strategies")

	// Create the Strategies adapter:
	strategiesRepo := mongoAdapters.NewStrategiesRepository(strategiesColl)
	// Create strategies service:
	strategiesSvc := strategiesUC.NewService(strategiesRepo)
	// Create strategies HTTP handlers:
	handlers := strategiesHTTP.NewHandlers(strategiesSvc)
	// Register strategies handlers:
	strategiesHTTP.RegisterRoutes(app.httpRouter, handlers)

	return app, nil
}

func (a *application) Run(ctx context.Context) error {
	return a.httpRouter.Run(fmt.Sprintf(":%d", a.cfg.HTTPConfig.Port))
}

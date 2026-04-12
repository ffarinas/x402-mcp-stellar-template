// x402-mcp-stellar-template backend composition root.
//
// Everything this binary does:
//   1. Load env config (backend/.env)
//   2. Connect to Postgres (persistence for calls, pricing, sessions)
//   3. Instantiate the Rivalyze example (the replaceable part)
//   4. Start the HTTP server with the x402 + SEP-10 wire
//
// The example (Rivalyze / sentiment analysis) is constructed here and
// injected into NewServer via the X402EndpointRegistry interface. The wire
// in internal/api/ never imports the example — replace example/rivalyze/
// with your own package when forking the template and update this file.
package main

import (
	"database/sql"
	"log"
	"os"
	"time"

	rivalyzehandlers "github.com/ffarinas/x402-mcp-stellar-template/example/rivalyze/handlers"
	"github.com/ffarinas/x402-mcp-stellar-template/internal/api"
	"github.com/ffarinas/x402-mcp-stellar-template/internal/config"
	db "github.com/ffarinas/x402-mcp-stellar-template/internal/db/sqlc"

	"github.com/getsentry/sentry-go"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("cannot load config: %v", err)
	}

	// Configure logger
	logrus.SetFormatter(&logrus.JSONFormatter{})
	if cfg.Env == "development" {
		logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
	logrus.SetOutput(os.Stdout)

	// Sentry — initialize early so panics during startup are captured
	if cfg.SentryDSN != "" {
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              cfg.SentryDSN,
			Environment:      cfg.Env,
			TracesSampleRate: 0.1,
			AttachStacktrace: true,
		})
		if err != nil {
			logrus.WithError(err).Warn("Sentry initialization failed")
		} else {
			logrus.Info("Sentry initialized")
			defer sentry.Flush(2 * time.Second)
			logrus.AddHook(newSentryLogrusHook())
		}
	}

	// Connect to PostgreSQL
	sqlDB, err := sql.Open("postgres", cfg.DBSource)
	if err != nil {
		logrus.WithError(err).Fatal("cannot connect to database")
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		logrus.WithError(err).Fatal("cannot ping database")
	}
	logrus.Info("connected to database")

	store := db.NewStore(sqlDB)

	// Example: Rivalyze — a sentiment analysis service built on top of the
	// wire. Single paid endpoint (/api/x402/sentiment) that calls Apify for
	// real-time social media scraping and OpenAI for sentiment analysis.
	// Falls back to deterministic mock if APIFY_TOKEN or OPENAI_API_KEY are
	// not set. Replace this package when forking the template for your SaaS.
	exampleEndpoints := rivalyzehandlers.New()

	server, err := api.NewServer(cfg, store, exampleEndpoints)
	if err != nil {
		logrus.WithError(err).Fatal("cannot create server")
	}

	// Public demo endpoint — calls the same Apify+OpenAI handler WITHOUT
	// the x402 paywall. Used by the landing page at rivalyze.ffarinas.com
	// so judges can see a REAL response without needing to sign a payment.
	// The cost is absorbed by the operator (~$0.02/call in Apify+OpenAI).
	server.Router().POST("/api/demo/sentiment", exampleEndpoints.X402Sentiment)

	logrus.WithField("address", cfg.ServerAddress).Info("starting HTTP server")
	if err := server.Start(cfg.ServerAddress); err != nil {
		logrus.WithError(err).Fatal("cannot start server")
	}
}

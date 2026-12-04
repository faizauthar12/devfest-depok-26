// Command devfest26 serves the hairstyle try-on API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"cloud.google.com/go/firestore"

	"devfest26/internal/api"
	"devfest26/internal/catalog"
	"devfest26/internal/repositories"
	"devfest26/internal/services"
	"devfest26/internal/utils"
)

// Each generated photo costs about $0.034, so these two numbers bound the bill:
// 5 per user for life, and 300 a day across every user (about $10).
const (
	rendersPerUser = 5
	rendersPerDay  = 300
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func must[T any](v T, err error) T {
	if err != nil {
		slog.Error("start-up failed", "err", err)
		os.Exit(1)
	}
	return v
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	project := env("GOOGLE_CLOUD_PROJECT", "")
	if project == "" {
		slog.Error("GOOGLE_CLOUD_PROJECT is required")
		os.Exit(1)
	}
	firebaseProject := env("FIREBASE_PROJECT_ID", project)
	retention := time.Duration(must(strconv.Atoi(env("RETENTION_DAYS", "7")))) * 24 * time.Hour

	cat := must(catalog.Load())
	db := must(firestore.NewClient(ctx, project))
	defer db.Close()
	store := must(utils.NewStore(ctx, must(requireEnv("BUCKET_NAME"))))
	model := must(utils.NewModel(ctx, project))
	verifier := must(utils.NewVerifier(ctx, firebaseProject))

	userRepository := repositories.NewUserRepository(db)
	lookRepository := repositories.NewLookRepository(db)
	analyze := services.NewAnalyzeService(model, cat, services.NewLimiter(5*time.Second), env("ANALYZE_MODEL", "gemma-4-26b-a4b-it-maas"), env("ANALYZE_FALLBACK_MODEL", "gemini-3.5-flash-lite"))
	looks := services.NewLookService(userRepository, lookRepository, store, cat, retention)
	render := services.NewRenderService(userRepository, lookRepository, looks, store, model, cat, env("IMAGE_MODEL", "gemini-3.1-flash-lite-image"), rendersPerUser, rendersPerDay)

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           api.NewServer(verifier, cat, analyze, looks, render).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      70 * time.Second,
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func requireEnv(k string) (string, error) {
	if v := os.Getenv(k); v != "" {
		return v, nil
	}
	return "", errors.New(k + " is required")
}

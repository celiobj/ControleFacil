package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"controle-facil/backend-go/internal/config"
	"controle-facil/backend-go/internal/database"
	"controle-facil/backend-go/internal/documents"
	"controle-facil/backend-go/internal/handler"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET must be configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	postgres, err := database.Connect(ctx, cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer postgres.Close()

	users := repository.NewUserRepository(postgres.Pool)
	properties := repository.NewPropertyRepository(postgres.Pool)
	acquisitions := repository.NewAcquisitionRepository(postgres.Pool)
	partners := repository.NewPartnerRepository(postgres.Pool)
	auctions := repository.NewAuctionRepository(postgres.Pool)
	expenses := repository.NewExpenseRepository(postgres.Pool)
	renovations := repository.NewRenovationRepository(postgres.Pool)
	sales := repository.NewSaleRepository(postgres.Pool)
	financials := repository.NewFinancialRepository(postgres.Pool)
	scenarios := repository.NewScenarioRepository(postgres.Pool, financials)
	reports := repository.NewDashboardRepository(postgres.Pool)
	documentRepository := repository.NewDocumentRepository(postgres.Pool)
	documentService, err := documents.NewService(documentRepository, cfg.UploadDir)
	if err != nil {
		log.Fatalf("document storage configuration error: %v", err)
	}
	events := repository.NewEventRepository(postgres.Pool)
	checklists := repository.NewChecklistRepository(postgres.Pool)
	regularization := repository.NewRegularizationRepository(postgres.Pool)
	possession := repository.NewPossessionRepository(postgres.Pool)
	tokens := security.NewJWTManager(cfg.JWTSecret)
	startExpiredNegotiationWorker(context.Background(), properties, cfg.ExpiredNegotiationWorkerEnabled)
	server := &http.Server{
		Addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler: handler.NewRouterWithStores(users, tokens, handler.RouteStores{
			Properties: properties, Acquisitions: acquisitions, Partners: partners, Auctions: auctions,
			Expenses: expenses, Renovations: renovations, Sales: sales,
			Financial: financials, Scenarios: scenarios, Reports: reports, Documents: documentService,
			Events: events, Checklists: checklists, Regularization: regularization, Possession: possession,
		}, handler.RouterOptions{
			PublicRegistrationEnabled: cfg.AuthRegistrationEnabled,
			AdditionalCORSOrigins:     cfg.AdditionalCORSOrigins,
			Production:                cfg.Environment == "prd",
			TrustedProxies:            cfg.TrustedProxies,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Controle Fácil Go API listening at %s (%s)", server.Addr, cfg.Environment)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-serverErrors:
		log.Fatalf("HTTP server stopped: %v", err)
	case <-signals:
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

type negotiationCanceller interface {
	CancelExpiredNegotiations(context.Context) (int64, error)
}

func startExpiredNegotiationWorker(ctx context.Context, properties negotiationCanceller, enabled bool) bool {
	if !enabled {
		return false
	}
	go runExpiredNegotiationWorker(ctx, properties)
	return true
}

func runExpiredNegotiationWorker(ctx context.Context, properties negotiationCanceller) {
	run := func() {
		count, err := properties.CancelExpiredNegotiations(ctx)
		if err != nil {
			log.Printf("failed to cancel expired property negotiations: %v", err)
			return
		}
		if count > 0 {
			log.Printf("cancelled %d expired property negotiations", count)
		}
	}
	run()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

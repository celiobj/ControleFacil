package migrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRunAgainstDisposablePostgres(t *testing.T) {
	databaseURL := os.Getenv("GO_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("GO_TEST_DATABASE_URL is not configured")
	}

	pool := openDisposableTestPool(t, databaseURL)
	migrationDirectory := filepath.Join("..", "..", "backend", "prisma", "migrations")
	items, err := Load(migrationDirectory)
	if err != nil {
		t.Fatalf("load project migrations: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	initial, err := takeDatabaseSnapshot(ctx, pool)
	if err != nil {
		t.Fatalf("inspect test database: %v", err)
	}
	if initial.applicationTables == 0 && initial.migrationRows == 0 {
		if err := Run(ctx, pool, migrationDirectory); err != nil {
			t.Fatalf("apply migrations to empty test database: %v", err)
		}
		applied, err := readApplied(ctx, pool)
		if err != nil {
			t.Fatalf("read applied migrations: %v", err)
		}
		pending, err := Pending(items, applied)
		if err != nil {
			t.Fatalf("validate history after first run: %v", err)
		}
		if len(pending) != 0 {
			t.Fatalf("first run left %d migrations pending", len(pending))
		}
		initial, err = takeDatabaseSnapshot(ctx, pool)
		if err != nil {
			t.Fatalf("inspect migrated test database: %v", err)
		}
	} else if !initial.historyExists || initial.migrationRows == 0 || initial.applicationTables == 0 {
		t.Fatal("test database is neither empty nor a Prisma-migrated database; refusing to run")
	} else {
		applied, err := readApplied(ctx, pool)
		if err != nil {
			t.Fatalf("read existing applied migrations: %v", err)
		}
		pending, err := Pending(items, applied)
		if err != nil {
			t.Fatalf("validate existing migration history: %v", err)
		}
		if len(pending) != 0 {
			t.Fatalf("test database is not fully migrated: %d migrations pending", len(pending))
		}
	}

	if err := Run(ctx, pool, migrationDirectory); err != nil {
		t.Fatalf("run migrations against already-migrated test database: %v", err)
	}
	final, err := takeDatabaseSnapshot(ctx, pool)
	if err != nil {
		t.Fatalf("inspect final test database: %v", err)
	}
	if final != initial {
		t.Fatalf("second run changed the database: before=%+v after=%+v", initial, final)
	}
	verifyUserPersistence(t, ctx, pool)
	verifyPropertyPersistence(t, ctx, pool)
	verifyFinancialScenarioPersistence(t, ctx, pool)
	verifyDashboardPersistence(t, ctx, pool)
	verifyDocumentsPersistence(t, ctx, pool)
	verifyPhaseEightPersistence(t, ctx, pool)
}

func openDisposableTestPool(t *testing.T, databaseURL string) *pgxpool.Pool {
	t.Helper()

	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		t.Fatal("GO_TEST_DATABASE_URL must be a PostgreSQL URI")
	}
	databaseName := strings.Trim(parsed.Path, "/")
	if !strings.Contains(strings.ToLower(databaseName), "test") {
		t.Fatal("GO_TEST_DATABASE_URL database name must include 'test'")
	}
	host := parsed.Hostname()
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		t.Fatal("GO_TEST_DATABASE_URL must target localhost or a loopback address")
	}

	query := parsed.Query()
	query.Del("schema")
	parsed.RawQuery = query.Encode()
	config, err := pgxpool.ParseConfig(parsed.String())
	if err != nil {
		t.Fatal("GO_TEST_DATABASE_URL is not a valid PostgreSQL connection URI")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to disposable PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping disposable PostgreSQL: %v", err)
	}
	return pool
}

type testDatabaseSnapshot struct {
	historyExists     bool
	applicationTables int64
	migrationRows     int64
	migrationRecords  string
}

func takeDatabaseSnapshot(ctx context.Context, pool *pgxpool.Pool) (testDatabaseSnapshot, error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return testDatabaseSnapshot{}, err
	}
	defer conn.Release()

	var snapshot testDatabaseSnapshot
	if err := conn.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM pg_catalog.pg_class AS relation
		JOIN pg_catalog.pg_namespace AS namespace
			ON namespace.oid = relation.relnamespace
		WHERE namespace.nspname = 'public'
			AND relation.relkind IN ('r', 'p')
			AND relation.relname <> '_prisma_migrations'
	`).Scan(&snapshot.applicationTables); err != nil {
		return testDatabaseSnapshot{}, err
	}
	if err := conn.QueryRow(ctx, `
		SELECT to_regclass('public._prisma_migrations') IS NOT NULL
	`).Scan(&snapshot.historyExists); err != nil {
		return testDatabaseSnapshot{}, err
	}
	if !snapshot.historyExists {
		return snapshot, nil
	}
	if err := conn.QueryRow(ctx, `
		SELECT COUNT(*),
			COALESCE(string_agg(
				migration_name || ':' || checksum || ':' ||
				COALESCE(finished_at::text, '') || ':' ||
				COALESCE(rolled_back_at::text, ''),
				E'\n' ORDER BY started_at
			), '')
		FROM public."_prisma_migrations"
	`).Scan(&snapshot.migrationRows, &snapshot.migrationRecords); err != nil {
		return testDatabaseSnapshot{}, err
	}
	return snapshot, nil
}

func readApplied(ctx context.Context, pool *pgxpool.Pool) (map[string]AppliedMigration, error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT to_regclass('public._prisma_migrations') IS NOT NULL").Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("Prisma migration history table does not exist")
	}
	return loadApplied(ctx, conn)
}

func verifyUserPersistence(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	users := repository.NewUserRepository(pool)
	email := fmt.Sprintf("migration-test-%s@example.test", uuid.NewString())
	created, err := users.Create(ctx, repository.CreateUserParams{
		Name:         "Migration Integration Test",
		Email:        email,
		PasswordHash: "integration-only-hash",
	})
	if err != nil {
		t.Fatalf("insert user into migrated schema: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM users WHERE id = $1", created.ID); err != nil {
			t.Errorf("remove integration-test user: %v", err)
		}
	})
	if created.Role != "INVESTIDOR" || !created.Active || created.SessionVersion != 1 {
		t.Fatalf("unexpected database defaults for created user: role=%q active=%t", created.Role, created.Active)
	}

	byEmail, err := users.ByEmail(ctx, email)
	if err != nil || byEmail.ID != created.ID || byEmail.Password != "integration-only-hash" {
		t.Fatalf("read user by email: user=%+v err=%v", byEmail, err)
	}
	byID, err := users.ByID(ctx, created.ID)
	if err != nil || byID.Email != email {
		t.Fatalf("read user by ID: user=%+v err=%v", byID, err)
	}

	name := "Updated Integration User"
	role := "ADMIN"
	active := false
	hash := "updated-integration-only-hash"
	updated, err := users.Update(ctx, repository.UpdateUserParams{ID: created.ID, Name: &name})
	if err != nil || updated.SessionVersion != 1 {
		t.Fatalf("name change must preserve the session version: version=%d err=%v", updated.SessionVersion, err)
	}
	updated, err = users.Update(ctx, repository.UpdateUserParams{ID: created.ID, PasswordHash: &hash})
	if err != nil || updated.SessionVersion != 2 {
		t.Fatalf("password change must increment the session version: version=%d err=%v", updated.SessionVersion, err)
	}
	updated, err = users.Update(ctx, repository.UpdateUserParams{ID: created.ID, Role: &role})
	if err != nil || updated.SessionVersion != 3 {
		t.Fatalf("role change must increment the session version: version=%d err=%v", updated.SessionVersion, err)
	}
	updated, err = users.Update(ctx, repository.UpdateUserParams{ID: created.ID, Active: &active})
	if err != nil || updated.SessionVersion != 4 {
		t.Fatalf("deactivation must increment the session version: version=%d err=%v", updated.SessionVersion, err)
	}
	if updated.Name != name || updated.Role != role || updated.Active {
		t.Fatalf("unexpected updated user: %+v", updated)
	}
	byEmail, err = users.ByEmail(ctx, email)
	if err != nil || byEmail.Password != hash {
		t.Fatalf("verify updated password hash: user=%+v err=%v", byEmail, err)
	}

	listed, err := users.List(ctx)
	if err != nil {
		t.Fatalf("list users in migrated schema: %v", err)
	}
	found := false
	for _, user := range listed {
		if user.ID == created.ID {
			found = true
			if user.Password != "" {
				t.Fatal("user list unexpectedly returned a password hash")
			}
			break
		}
	}
	if !found {
		t.Fatal("created user was not returned by the user list query")
	}
}

func verifyPropertyPersistence(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	users := repository.NewUserRepository(pool)
	user, err := users.Create(ctx, repository.CreateUserParams{
		Name: "Property Integration Test", Email: fmt.Sprintf("property-test-%s@example.test", uuid.NewString()),
		PasswordHash: "integration-only-hash",
	})
	if err != nil {
		t.Fatalf("create property status-event actor: %v", err)
	}

	verifyOperationsPersistence := func(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
		t.Helper()
		users := repository.NewUserRepository(pool)
		user, err := users.Create(ctx, repository.CreateUserParams{
			Name: "Operations Integration Test", Email: fmt.Sprintf("operations-test-%s@example.test", uuid.NewString()),
			PasswordHash: "integration-only-hash",
		})
		if err != nil {
			t.Fatalf("create auction event actor: %v", err)
		}
		t.Cleanup(func() {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := pool.Exec(cleanupCtx, "DELETE FROM users WHERE id = $1", user.ID); err != nil {
				t.Errorf("remove operations integration-test actor: %v", err)
			}
		})

		partners := repository.NewPartnerRepository(pool)
		createPartner := func(kind, name string) string {
			t.Helper()
			raw, err := partners.Create(ctx, model.PartnerInput{
				Type: model.Optional[string]{Set: true, Value: kind},
				Name: model.Optional[string]{Set: true, Value: name},
			})
			if err != nil {
				t.Fatalf("create %s partner: %v", kind, err)
			}
			var created map[string]any
			if err := json.Unmarshal(raw, &created); err != nil {
				t.Fatalf("decode %s partner: %v", kind, err)
			}
			id, _ := created["id"].(string)
			if id == "" {
				t.Fatalf("created %s partner has no id: %s", kind, raw)
			}
			t.Cleanup(func() {
				cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if _, err := pool.Exec(cleanupCtx, "DELETE FROM partners WHERE id = $1", id); err != nil {
					t.Errorf("remove %s integration-test partner: %v", kind, err)
				}
			})
			return id
		}
		auctioneerID := createPartner("LEILOEIRO", "Integration Auctioneer")
		brokerID := createPartner("CORRETOR", "Integration Broker")
		wrongTypeID := createPartner("COMPRADOR", "Integration Buyer")
		contractorID := createPartner("EMPREITEIRA", "Integration Contractor")

		properties := repository.NewPropertyRepository(pool)
		created, err := properties.Create(ctx, model.PropertyInput{
			Title:        model.Optional[string]{Set: true, Value: "Operations Integration Property"},
			Type:         model.Optional[string]{Set: true, Value: "CASA"},
			Address:      model.Optional[string]{Set: true, Value: "Rua de Teste"},
			Neighborhood: model.Optional[string]{Set: true, Value: "Centro"},
			City:         model.Optional[string]{Set: true, Value: "Cidade de Teste"},
			State:        model.Optional[string]{Set: true, Value: "SP"},
		})
		if err != nil {
			t.Fatalf("create operations integration property: %v", err)
		}
		var propertyFields map[string]any
		if err := json.Unmarshal(created, &propertyFields); err != nil {
			t.Fatalf("decode operations property: %v", err)
		}
		propertyID, _ := propertyFields["id"].(string)
		injected, err := properties.List(ctx, model.PropertyFilters{
			City: "' OR 1=1 --", Page: 1, Limit: 20,
		})
		if err != nil || len(injected.Data) != 0 || injected.Meta.Total != 0 {
			t.Fatalf("SQL-like city filter changed query semantics: total=%d err=%v", injected.Meta.Total, err)
		}
		t.Cleanup(func() {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := pool.Exec(cleanupCtx, "DELETE FROM properties WHERE id = $1", propertyID); err != nil {
				t.Errorf("remove operations integration-test property: %v", err)
			}
		})

		acquisitions := repository.NewAcquisitionRepository(pool)
		acquisitionInput := model.AcquisitionInput{
			PropertyID:    model.Optional[string]{Set: true, Value: propertyID},
			PurchasePrice: model.DecimalInput{Set: true, Value: "123456.78"},
			Status:        model.Optional[string]{Set: true, Value: "COMPLETED"},
			Source:        model.Optional[string]{Set: true, Value: "AUCTION"},
		}
		acquisition, err := acquisitions.Create(ctx, acquisitionInput)
		if err != nil {
			t.Fatalf("create acquisition: %v", err)
		}
		var acquisitionFields map[string]json.RawMessage
		if err := json.Unmarshal(acquisition, &acquisitionFields); err != nil {
			t.Fatalf("decode acquisition response: %v", err)
		}
		var acquisitionProperty map[string]any
		if err := json.Unmarshal(acquisitionFields["property"], &acquisitionProperty); err != nil ||
			acquisitionProperty["id"] != propertyID {
			t.Fatalf("acquisition response should include its property: property=%v err=%v", acquisitionProperty, err)
		}
		if _, err := acquisitions.Create(ctx, acquisitionInput); err == nil {
			t.Fatal("duplicate acquisition for the same property should fail")
		}
		var acquisitionID string
		if err := json.Unmarshal(acquisitionFields["id"], &acquisitionID); err != nil || acquisitionID == "" {
			t.Fatalf("acquisition response should include its ID: id=%q err=%v", acquisitionID, err)
		}
		updatedAcquisition, err := acquisitions.Update(ctx, acquisitionID, model.AcquisitionInput{
			Notes:         model.Optional[string]{Set: true, Null: true},
			PurchasePrice: model.DecimalInput{Set: true, Value: "123500"},
		})
		if err != nil || !strings.Contains(string(updatedAcquisition), `"purchasePrice":"123500"`) {
			t.Fatalf("partial acquisition update failed: %s err=%v", updatedAcquisition, err)
		}

		partnersList, err := partners.List(ctx, model.PartnerFilters{Type: "LEILOEIRO", TypeProvided: true, Search: "integration"})
		if err != nil || len(partnersList) < 1 {
			t.Fatalf("partner filters did not match the created auctioneer: count=%d err=%v", len(partnersList), err)
		}
		foundAuctioneer := false
		for _, partner := range partnersList {
			if strings.Contains(string(partner), auctioneerID) {
				foundAuctioneer = true
				break
			}
		}
		if !foundAuctioneer {
			t.Fatal("partner filters did not return the created auctioneer")
		}
		if _, err := partners.Update(ctx, auctioneerID, model.PartnerInput{
			Email: model.Optional[string]{Set: true, Null: true},
		}); err != nil {
			t.Fatalf("update partner optional field to null: %v", err)
		}

		auctions := repository.NewAuctionRepository(pool)
		auctionInput := model.AuctionInput{
			PropertyID:          model.Optional[string]{Set: true, Value: propertyID},
			AuctioneerPartnerID: model.Optional[string]{Set: true, Value: auctioneerID},
			BrokerPartnerID:     model.Optional[string]{Set: true, Value: brokerID},
			AuctionValue:        model.DecimalInput{Set: true, Value: "100000.50"},
			AuctionDate:         model.Optional[string]{Set: true, Value: "2025-03-04T12:30:00.000"},
		}
		if _, err := auctions.Upsert(ctx, model.AuctionInput{
			PropertyID:          auctionInput.PropertyID,
			AuctioneerPartnerID: model.Optional[string]{Set: true, Value: wrongTypeID},
			AuctionValue:        auctionInput.AuctionValue, AuctionDate: auctionInput.AuctionDate,
		}, user.ID); !errors.Is(err, repository.ErrInvalidAuctionPartner) {
			t.Fatalf("auction should reject partner with wrong type: %v", err)
		}
		auction, err := auctions.Upsert(ctx, auctionInput, user.ID)
		if err != nil {
			t.Fatalf("create auction: %v", err)
		}
		if strings.Contains(string(auction), `"property"`) ||
			!strings.Contains(string(auction), `"auctioneer":"Integration Auctioneer"`) ||
			!strings.Contains(string(auction), `"broker":"Integration Broker"`) {
			t.Fatalf("auction create should return standalone record with partner-name fallbacks: %s", auction)
		}
		listedAuctions, err := auctions.List(ctx)
		foundAuction := false
		for _, listed := range listedAuctions {
			if strings.Contains(string(listed), propertyID) && strings.Contains(string(listed), `"property"`) {
				foundAuction = true
				break
			}
		}
		if err != nil || !foundAuction {
			t.Fatalf("auction list should include property: auctions=%v err=%v", listedAuctions, err)
		}
		var status string
		if err := pool.QueryRow(ctx, "SELECT status::text FROM properties WHERE id = $1", propertyID).Scan(&status); err != nil || status != "ARREMATADO" {
			t.Fatalf("auction should mark the property as acquired: status=%q err=%v", status, err)
		}
		var eventCount, statusCount int64
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_events
			WHERE property_id = $1 AND user_id = $2 AND type = 'ARREMATACAO'
		`, propertyID, user.ID).Scan(&eventCount); err != nil || eventCount != 1 {
			t.Fatalf("auction event mismatch: count=%d err=%v", eventCount, err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_status_history
			WHERE property_id = $1 AND to_status = 'ARREMATADO'
		`, propertyID).Scan(&statusCount); err != nil || statusCount != 1 {
			t.Fatalf("auction status history mismatch: count=%d err=%v", statusCount, err)
		}
		auctionInput.AuctionValue = model.DecimalInput{Set: true, Value: "110000"}
		auctionInput.AuctionDate = model.Optional[string]{Set: true, Value: "2025-03-05T12:30:00.000"}
		if _, err := auctions.Upsert(ctx, auctionInput, user.ID); err != nil {
			t.Fatalf("upsert existing auction: %v", err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_events
			WHERE property_id = $1 AND user_id = $2 AND type = 'ARREMATACAO'
		`, propertyID, user.ID).Scan(&eventCount); err != nil || eventCount != 2 {
			t.Fatalf("auction upsert should always add an event: count=%d err=%v", eventCount, err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_status_history
			WHERE property_id = $1 AND to_status = 'ARREMATADO'
		`, propertyID).Scan(&statusCount); err != nil || statusCount != 1 {
			t.Fatalf("auction upsert should not duplicate unchanged status history: count=%d err=%v", statusCount, err)
		}

		renovations := repository.NewRenovationRepository(pool)
		renovationInput := model.RenovationInput{
			PropertyID:        model.Optional[string]{Set: true, Value: propertyID},
			Description:       model.Optional[string]{Set: true, Value: "Integration renovation"},
			SupplierPartnerID: model.Optional[string]{Set: true, Value: contractorID},
			PlannedAmount:     model.DecimalInput{Set: true, Value: "12000.50"},
			ContractedAmount:  model.DecimalInput{Set: true, Value: "11500"},
			ActualAmount:      model.DecimalInput{Set: true, Value: "8000.25"},
			StartDate:         model.Optional[string]{Set: true, Value: "2025-03-06T00:00:00.000"},
			EndDate:           model.Optional[string]{Set: true, Value: "2025-04-06T00:00:00.000"},
		}
		if _, err := renovations.Create(ctx, model.RenovationInput{
			PropertyID: renovationInput.PropertyID, Description: renovationInput.Description,
			SupplierPartnerID: model.Optional[string]{Set: true, Value: wrongTypeID},
		}); !errors.Is(err, repository.ErrInvalidOperationPartner) {
			t.Fatalf("renovation should reject a non-contractor partner: %v", err)
		}
		renovation, err := renovations.Create(ctx, renovationInput)
		if err != nil || !strings.Contains(string(renovation), `"supplier":"Integration Contractor"`) ||
			!strings.Contains(string(renovation), `"status":"PLANEJADA"`) ||
			!strings.Contains(string(renovation), `"plannedAmount":"12000.5"`) ||
			!strings.Contains(string(renovation), `"actualAmount":"8000.25"`) {
			t.Fatalf("renovation defaults, partner fallback, or Decimal values differ: %s err=%v", renovation, err)
		}
		listedRenovations, err := renovations.List(ctx, propertyID)
		if err != nil || len(listedRenovations) != 1 ||
			!strings.Contains(string(listedRenovations[0]), `"propertyId":"`+propertyID+`"`) {
			t.Fatalf("renovation list should filter by property: renovations=%v err=%v", listedRenovations, err)
		}
		var renovationFields map[string]any
		if err := json.Unmarshal(renovation, &renovationFields); err != nil {
			t.Fatalf("decode renovation response: %v", err)
		}
		renovationID, _ := renovationFields["id"].(string)

		expenses := repository.NewExpenseRepository(pool)
		expenseInput := model.ExpenseInput{
			PropertyID:          model.Optional[string]{Set: true, Value: propertyID},
			Category:            model.Optional[string]{Set: true, Value: "REFORMA"},
			FinancialCategory:   model.Optional[string]{Set: true, Value: "RENOVATION"},
			RenovationID:        model.Optional[string]{Set: true, Value: renovationID},
			ContractorPartnerID: model.Optional[string]{Set: true, Value: contractorID},
			Description:         model.Optional[string]{Set: true, Value: "Integration renovation payment"},
			Amount:              model.DecimalInput{Set: true, Value: "1234.56"},
			Date:                model.Optional[string]{Set: true, Value: "2025-03-07T00:00:00.000"},
			Notes:               model.Optional[string]{Set: true, Value: "Linked payment"},
		}
		if _, err := expenses.Create(ctx, model.ExpenseInput{
			PropertyID: expenseInput.PropertyID, Category: expenseInput.Category,
			Description: expenseInput.Description, Amount: expenseInput.Amount, Date: expenseInput.Date,
			ContractorPartnerID: model.Optional[string]{Set: true, Value: wrongTypeID},
		}); !errors.Is(err, repository.ErrInvalidOperationPartner) {
			t.Fatalf("expense should reject a non-contractor partner: %v", err)
		}
		expense, err := expenses.Create(ctx, expenseInput)
		if err != nil || !strings.Contains(string(expense), `"status":"PENDENTE"`) ||
			!strings.Contains(string(expense), `"contractor":"Integration Contractor"`) ||
			!strings.Contains(string(expense), `"amount":"1234.56"`) {
			t.Fatalf("expense default status, partner fallback, or Decimal value differs: %s err=%v", expense, err)
		}
		listedExpenses, err := expenses.List(ctx, propertyID)
		if err != nil || len(listedExpenses) != 1 ||
			!strings.Contains(string(listedExpenses[0]), `"property":{"code":"`) ||
			!strings.Contains(string(listedExpenses[0]), `"renovationId"`) {
			t.Fatalf("expense list should include property and renovation relation keys: expenses=%v err=%v", listedExpenses, err)
		}
		var expenseFields map[string]any
		if err := json.Unmarshal(expense, &expenseFields); err != nil {
			t.Fatalf("decode expense response: %v", err)
		}
		expenseID, _ := expenseFields["id"].(string)
		updatedExpense, err := expenses.UpdateStatus(ctx, expenseID, "EFETIVADA")
		if err != nil || !strings.Contains(string(updatedExpense), `"status":"EFETIVADA"`) {
			t.Fatalf("expense status update failed: %s err=%v", updatedExpense, err)
		}
		if _, err := partners.Remove(ctx, contractorID); err != nil {
			t.Fatalf("delete related contractor partner: %v", err)
		}
		var contractorPartnerID, supplierPartnerID *string
		if err := pool.QueryRow(ctx, `
			SELECT contractor_partner_id FROM expenses WHERE id = $1
		`, expenseID).Scan(&contractorPartnerID); err != nil || contractorPartnerID != nil {
			t.Fatalf("deleting contractor should null its expense relation: id=%v err=%v", contractorPartnerID, err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT supplier_partner_id FROM renovations WHERE property_id = $1
		`, propertyID).Scan(&supplierPartnerID); err != nil || supplierPartnerID != nil {
			t.Fatalf("deleting contractor should null its renovation relation: id=%v err=%v", supplierPartnerID, err)
		}
		if _, err := expenses.Remove(ctx, expenseID); err != nil {
			t.Fatalf("delete expense: %v", err)
		}
		if listedExpenses, err := expenses.List(ctx, propertyID); err != nil || len(listedExpenses) != 0 {
			t.Fatalf("deleted expense should no longer be listed: expenses=%v err=%v", listedExpenses, err)
		}

		sales := repository.NewSaleRepository(pool)
		saleInput := model.SaleInput{
			PropertyID:     model.Optional[string]{Set: true, Value: propertyID},
			BuyerPartnerID: model.Optional[string]{Set: true, Value: wrongTypeID},
			SaleAmount:     model.DecimalInput{Set: true, Value: "150000.75"},
			SaleDate:       model.Optional[string]{Set: true, Value: "2025-03-08T00:00:00.000"},
			Notes:          model.Optional[string]{Set: true, Value: "Integration sale"},
		}
		if _, err := sales.Upsert(ctx, model.SaleInput{
			PropertyID: saleInput.PropertyID, SaleAmount: saleInput.SaleAmount,
			SaleDate:       saleInput.SaleDate,
			BuyerPartnerID: model.Optional[string]{Set: true, Value: contractorID},
		}, user.ID); !errors.Is(err, repository.ErrInvalidOperationPartner) {
			t.Fatalf("sale should reject a non-buyer partner: %v", err)
		}
		sale, err := sales.Upsert(ctx, saleInput, user.ID)
		if err != nil || !strings.Contains(string(sale), `"buyer":"Integration Buyer"`) ||
			!strings.Contains(string(sale), `"saleAmount":"150000.75"`) ||
			!strings.Contains(string(sale), `"brokerage":"0"`) ||
			!strings.Contains(string(sale), `"taxes":"0"`) ||
			strings.Contains(string(sale), `"property"`) {
			t.Fatalf("sale partner fallback, Decimal, or create response differs: %s err=%v", sale, err)
		}
		listedSales, err := sales.List(ctx)
		foundSale := false
		for _, listed := range listedSales {
			if strings.Contains(string(listed), propertyID) && strings.Contains(string(listed), `"property"`) {
				foundSale = true
			}
		}
		if err != nil || !foundSale {
			t.Fatalf("sale list should include its property: sales=%v err=%v", listedSales, err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_events
			WHERE property_id = $1 AND user_id = $2 AND type = 'VENDA'
		`, propertyID, user.ID).Scan(&eventCount); err != nil || eventCount != 1 {
			t.Fatalf("sale event mismatch: count=%d err=%v", eventCount, err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_status_history
			WHERE property_id = $1 AND to_status = 'VENDIDO'
		`, propertyID).Scan(&statusCount); err != nil || statusCount != 1 {
			t.Fatalf("sale status history mismatch: count=%d err=%v", statusCount, err)
		}
		saleInput.SaleAmount = model.DecimalInput{Set: true, Value: "160000"}
		saleInput.SaleDate = model.Optional[string]{Set: true, Value: "2025-03-09T00:00:00.000"}
		if _, err := sales.Upsert(ctx, saleInput, user.ID); err != nil {
			t.Fatalf("upsert existing sale: %v", err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_events
			WHERE property_id = $1 AND user_id = $2 AND type = 'VENDA'
		`, propertyID, user.ID).Scan(&eventCount); err != nil || eventCount != 2 {
			t.Fatalf("sale upsert should always add an event: count=%d err=%v", eventCount, err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT count(*) FROM property_status_history
			WHERE property_id = $1 AND to_status = 'VENDIDO'
		`, propertyID).Scan(&statusCount); err != nil || statusCount != 1 {
			t.Fatalf("sale upsert should not duplicate unchanged status history: count=%d err=%v", statusCount, err)
		}
		if _, err := partners.Remove(ctx, wrongTypeID); err != nil {
			t.Fatalf("delete related buyer partner: %v", err)
		}
		var buyerPartnerID *string
		if err := pool.QueryRow(ctx, `
			SELECT buyer_partner_id FROM sales WHERE property_id = $1
		`, propertyID).Scan(&buyerPartnerID); err != nil || buyerPartnerID != nil {
			t.Fatalf("deleting buyer should null its sale relation: id=%v err=%v", buyerPartnerID, err)
		}

		if _, err := partners.Remove(ctx, brokerID); err != nil {
			t.Fatalf("delete broker partner: %v", err)
		}
		var brokerPartnerID *string
		if err := pool.QueryRow(ctx, `
			SELECT broker_partner_id FROM auctions WHERE property_id = $1
		`, propertyID).Scan(&brokerPartnerID); err != nil || brokerPartnerID != nil {
			t.Fatalf("deleting related partner should set auction relation to null: id=%v err=%v", brokerPartnerID, err)
		}
	}
	verifyOperationsPersistence(t, ctx, pool)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM users WHERE id = $1", user.ID); err != nil {
			t.Errorf("remove property integration-test actor: %v", err)
		}
	})

	properties := repository.NewPropertyRepository(pool)
	createInput := func() model.PropertyInput {
		return model.PropertyInput{
			Title:        model.Optional[string]{Set: true, Value: "Integration Test Property"},
			Type:         model.Optional[string]{Set: true, Value: "CASA"},
			Address:      model.Optional[string]{Set: true, Value: "Rua de Teste"},
			Neighborhood: model.Optional[string]{Set: true, Value: "Centro"},
			City:         model.Optional[string]{Set: true, Value: "Cidade de Teste"},
			State:        model.Optional[string]{Set: true, Value: "SP"},
			TotalArea:    model.DecimalInput{Set: true, Value: "72.5"},
		}
	}
	created, err := properties.Create(ctx, createInput())
	if err != nil {
		t.Fatalf("create property in migrated schema: %v", err)
	}
	var createdFields map[string]any
	if err := json.Unmarshal(created, &createdFields); err != nil {
		t.Fatalf("decode created property: %v", err)
	}
	propertyID, _ := createdFields["id"].(string)
	code, _ := createdFields["code"].(string)
	if propertyID == "" || !strings.HasPrefix(code, "CF-") {
		t.Fatalf("created property has invalid identity/code: %s", created)
	}
	if _, exists := createdFields["auction"]; exists {
		t.Fatal("property create response must not include relations")
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM properties WHERE id = $1", propertyID); err != nil {
			t.Errorf("remove integration-test property: %v", err)
		}
	})

	var initialHistory, checklistItems int64
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM property_status_history WHERE property_id = $1
	`, propertyID).Scan(&initialHistory); err != nil || initialHistory != 1 {
		t.Fatalf("created property should have one initial status-history row: count=%d err=%v", initialHistory, err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM checklist_items item
		JOIN property_checklists checklist ON checklist.id = item.checklist_id
		WHERE checklist.property_id = $1
	`, propertyID).Scan(&checklistItems); err != nil || checklistItems != 56 {
		t.Fatalf("created property should have its default checklist: count=%d err=%v", checklistItems, err)
	}

	listed, err := properties.List(ctx, model.PropertyFilters{
		City: "cidade de teste", Neighborhood: "CENTRO", Page: 1, Limit: 10,
	})
	if err != nil || listed.Meta.Total < 1 {
		t.Fatalf("case-insensitive property filters failed: total=%d err=%v", listed.Meta.Total, err)
	}
	found, err := properties.Find(ctx, propertyID)
	if err != nil {
		t.Fatalf("load property with relations: %v", err)
	}
	var detail map[string]json.RawMessage
	if err := json.Unmarshal(found, &detail); err != nil {
		t.Fatalf("decode property detail: %v", err)
	}
	for _, relation := range []string{"auction", "expenses", "renovations", "sale", "statusHistory"} {
		if _, exists := detail[relation]; !exists {
			t.Errorf("property detail is missing relation %q", relation)
		}
	}

	updated, err := properties.Update(ctx, propertyID, model.PropertyInput{
		Status: model.Optional[string]{Set: true, Value: "ARREMATADO"},
	}, user.ID)
	if err != nil {
		t.Fatalf("update property status: %v", err)
	}
	if !strings.Contains(string(updated), `"status":"ARREMATADO"`) {
		t.Fatalf("status update did not persist: %s", updated)
	}
	var statusHistoryCount, eventCount int64
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM property_status_history WHERE property_id = $1
	`, propertyID).Scan(&statusHistoryCount); err != nil || statusHistoryCount != 2 {
		t.Fatalf("status transition history mismatch: count=%d err=%v", statusHistoryCount, err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM property_events
		WHERE property_id = $1 AND user_id = $2 AND type = 'STATUS_CHANGE'
	`, propertyID, user.ID).Scan(&eventCount); err != nil || eventCount != 1 {
		t.Fatalf("status transition event mismatch: count=%d err=%v", eventCount, err)
	}
	if _, err := properties.Remove(ctx, propertyID); err != nil {
		t.Fatalf("soft-remove property: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM property_status_history
		WHERE property_id = $1 AND to_status = 'CANCELADO'
	`, propertyID).Scan(&statusHistoryCount); err != nil || statusHistoryCount != 1 {
		t.Fatalf("soft-removal did not record cancellation history: count=%d err=%v", statusHistoryCount, err)
	}

	today := time.Now().In(time.Local).Format("2006-01-02")
	var existingExpired int64
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM properties
		WHERE status = 'EM_ANALISE' AND negotiation_deadline < $1::date
	`, today).Scan(&existingExpired); err != nil {
		t.Fatalf("check expired-property fixture precondition: %v", err)
	}
	if existingExpired != 0 {
		t.Fatalf("disposable test database has %d pre-existing expired properties; refusing to mutate them", existingExpired)
	}
	expiredInput := createInput()
	expiredInput.Title.Value = "Expired Integration Test Property"
	expiredInput.NegotiationDeadline = model.Optional[string]{
		Set: true, Value: time.Now().In(time.Local).AddDate(0, 0, -1).Format("2006-01-02"),
	}
	expired, err := properties.Create(ctx, expiredInput)
	if err != nil {
		t.Fatalf("create expired property: %v", err)
	}
	var expiredFields map[string]any
	if err := json.Unmarshal(expired, &expiredFields); err != nil {
		t.Fatalf("decode expired property: %v", err)
	}
	expiredID, _ := expiredFields["id"].(string)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM properties WHERE id = $1", expiredID); err != nil {
			t.Errorf("remove expired integration-test property: %v", err)
		}
	})
	cancelled, err := properties.CancelExpiredNegotiations(ctx)
	if err != nil || cancelled < 1 {
		t.Fatalf("expired negotiation cancellation failed: count=%d err=%v", cancelled, err)
	}
	expiredAfterCancellation, err := properties.Find(ctx, expiredID)
	if err != nil || !strings.Contains(string(expiredAfterCancellation), `"status":"CANCELADO"`) {
		t.Fatalf("expired property should be cancelled: property=%s err=%v", expiredAfterCancellation, err)
	}
}

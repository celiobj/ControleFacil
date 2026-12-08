package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const advisoryLockID int64 = 1128672845

var migrationDirectoryName = regexp.MustCompile(`^\d{14}_[a-z0-9_]+$`)

type Migration struct {
	Name     string
	Checksum string
	SQL      string
}

type AppliedMigration struct {
	Checksum   string
	Finished   bool
	RolledBack bool
}

func Load(directory string) ([]Migration, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read Prisma migration directory: %w", err)
	}
	migrations := make([]Migration, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if !migrationDirectoryName.MatchString(entry.Name()) {
			return nil, fmt.Errorf("invalid migration directory name %q", entry.Name())
		}
		path := filepath.Join(directory, entry.Name(), "migration.sql")
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", entry.Name(), err)
		}
		if len(strings.TrimSpace(string(content))) == 0 {
			return nil, fmt.Errorf("migration %q is empty", entry.Name())
		}
		sum := sha256.Sum256(content)
		migrations = append(migrations, Migration{
			Name:     entry.Name(),
			Checksum: hex.EncodeToString(sum[:]),
			SQL:      string(content),
		})
	}
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Name < migrations[j].Name
	})
	if len(migrations) == 0 {
		return nil, errors.New("no Prisma SQL migrations found")
	}
	return migrations, nil
}

func Run(ctx context.Context, pool *pgxpool.Pool, directory string) (err error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire connection for migrations: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", advisoryLockID); err != nil {
		return fmt.Errorf("lock schema migrations: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, unlockErr := conn.Exec(unlockCtx, "SELECT pg_advisory_unlock($1)", advisoryLockID); unlockErr != nil && err == nil {
			err = fmt.Errorf("unlock schema migrations: %w", unlockErr)
		}
	}()

	if err := ensureHistoryTable(ctx, conn); err != nil {
		return err
	}
	items, err := Load(directory)
	if err != nil {
		return err
	}
	applied, err := loadApplied(ctx, conn)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		applicationSchemaExists, err := applicationTablesExist(ctx, conn)
		if err != nil {
			return err
		}
		if applicationSchemaExists {
			return errors.New("application tables exist without Prisma migration history; refusing to reapply migrations")
		}
	}
	pending, err := Pending(items, applied)
	if err != nil {
		return err
	}
	for _, item := range pending {
		if err := apply(ctx, conn, item); err != nil {
			return err
		}
	}
	return nil
}

func Pending(items []Migration, applied map[string]AppliedMigration) ([]Migration, error) {
	known := make(map[string]struct{}, len(items))
	pending := make([]Migration, 0, len(items))
	pendingStarted := false
	for _, item := range items {
		known[item.Name] = struct{}{}
		record, exists := applied[item.Name]
		if !exists {
			pendingStarted = true
			pending = append(pending, item)
			continue
		}
		if pendingStarted {
			return nil, fmt.Errorf("Prisma history has a gap before migration %q", item.Name)
		}
		if record.Checksum != item.Checksum {
			return nil, fmt.Errorf("Prisma migration %q does not match its recorded checksum", item.Name)
		}
		if !record.Finished || record.RolledBack {
			return nil, fmt.Errorf("Prisma migration %q is incomplete or rolled back; resolve it before retrying", item.Name)
		}
	}
	for name := range applied {
		if _, exists := known[name]; !exists {
			return nil, fmt.Errorf("Prisma history contains unsupported migration %q", name)
		}
	}
	return pending, nil
}

func ensureHistoryTable(ctx context.Context, conn *pgxpool.Conn) error {
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT to_regclass('public._prisma_migrations') IS NOT NULL").Scan(&exists); err != nil {
		return fmt.Errorf("inspect Prisma migration history: %w", err)
	}
	if exists {
		return nil
	}

	applicationSchemaExists, err := applicationTablesExist(ctx, conn)
	if err != nil {
		return err
	}
	if applicationSchemaExists {
		return errors.New("application tables exist without Prisma migration history; refusing to reapply migrations")
	}

	_, err = conn.Exec(ctx, `
		CREATE TABLE public."_prisma_migrations" (
			"id" VARCHAR(36) NOT NULL PRIMARY KEY,
			"checksum" VARCHAR(64) NOT NULL,
			"finished_at" TIMESTAMP(3),
			"migration_name" VARCHAR(255) NOT NULL,
			"logs" TEXT,
			"rolled_back_at" TIMESTAMP(3),
			"started_at" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
			"applied_steps_count" INTEGER NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		return fmt.Errorf("create Prisma migration history: %w", err)
	}
	if _, err := conn.Exec(ctx, `
		CREATE INDEX IF NOT EXISTS "_prisma_migrations_migration_name_idx"
		ON public."_prisma_migrations" ("migration_name")
	`); err != nil {
		return fmt.Errorf("index Prisma migration history: %w", err)
	}
	return nil
}

func applicationTablesExist(ctx context.Context, conn *pgxpool.Conn) (bool, error) {
	var exists bool
	if err := conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_catalog.pg_class AS relation
			JOIN pg_catalog.pg_namespace AS namespace
				ON namespace.oid = relation.relnamespace
			WHERE namespace.nspname = 'public'
				AND relation.relkind IN ('r', 'p')
				AND relation.relname <> '_prisma_migrations'
		)
	`).Scan(&exists); err != nil {
		return false, fmt.Errorf("inspect existing application schema: %w", err)
	}
	return exists, nil
}

func loadApplied(ctx context.Context, conn *pgxpool.Conn) (map[string]AppliedMigration, error) {
	rows, err := conn.Query(ctx, `
		SELECT migration_name, checksum,
			finished_at IS NOT NULL, rolled_back_at IS NOT NULL
		FROM public."_prisma_migrations"
		ORDER BY started_at
	`)
	if err != nil {
		return nil, fmt.Errorf("read Prisma migration history: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]AppliedMigration)
	for rows.Next() {
		var name, checksum string
		var finished, rolledBack bool
		if err := rows.Scan(&name, &checksum, &finished, &rolledBack); err != nil {
			return nil, fmt.Errorf("scan Prisma migration history: %w", err)
		}
		if _, duplicate := applied[name]; duplicate {
			return nil, fmt.Errorf("Prisma history contains duplicate migration %q", name)
		}
		applied[name] = AppliedMigration{
			Checksum:   checksum,
			Finished:   finished,
			RolledBack: rolledBack,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Prisma migration history: %w", err)
	}
	return applied, nil
}

func apply(ctx context.Context, conn *pgxpool.Conn, item Migration) error {
	id := uuid.NewString()
	if _, err := conn.Exec(ctx, `
		INSERT INTO public."_prisma_migrations"
			("id", "checksum", "migration_name", "started_at", "applied_steps_count")
		VALUES ($1, $2, $3, now(), 0)
	`, id, item.Checksum, item.Name); err != nil {
		return fmt.Errorf("record start of migration %q: %w", item.Name, err)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration %q: %w", item.Name, err)
	}
	if _, err := tx.Exec(ctx, item.SQL, pgx.QueryExecModeSimpleProtocol); err != nil {
		_ = tx.Rollback(ctx)
		if _, recordErr := conn.Exec(ctx, `
			UPDATE public."_prisma_migrations" SET logs = $2 WHERE "id" = $1
		`, id, err.Error()); recordErr != nil {
			return fmt.Errorf("execute migration %q: %v; record failure: %w", item.Name, err, recordErr)
		}
		return fmt.Errorf("execute migration %q: %w", item.Name, err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public."_prisma_migrations"
		SET finished_at = now(), applied_steps_count = 1
		WHERE "id" = $1
	`, id); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("record completion of migration %q: %w", item.Name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %q: %w", item.Name, err)
	}
	return nil
}

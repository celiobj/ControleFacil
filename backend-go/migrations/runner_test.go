package migrations

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrdersAndChecksumsVersionedPrismaMigrations(t *testing.T) {
	directory := t.TempDir()
	for name, sql := range map[string]string{
		"20261201090000_first":  "SELECT 1;\n",
		"20261201100000_second": "SELECT 2;\n",
	} {
		path := filepath.Join(directory, name)
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "migration.sql"), []byte(sql), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	items, err := Load(directory)
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	if len(items) != 2 || items[0].Name != "20261201090000_first" || items[1].Name != "20261201100000_second" {
		t.Fatalf("migrations are not in version order: %+v", items)
	}
	if len(items[0].Checksum) != 64 || items[0].SQL != "SELECT 1;\n" {
		t.Fatalf("unexpected migration checksum or SQL: %+v", items[0])
	}
}

func TestLoadAcceptsCurrentProjectPrismaMigrations(t *testing.T) {
	directory := filepath.Join("..", "..", "backend", "prisma", "migrations")
	items, err := Load(directory)
	if err != nil {
		t.Fatalf("load project Prisma migrations: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected current project migrations to be discovered")
	}
}

func TestPendingSkipsRegisteredMigrationsAndRejectsChangedSQL(t *testing.T) {
	items := []Migration{
		{Name: "20261201090000_first", Checksum: "checksum-1"},
		{Name: "20261201100000_second", Checksum: "checksum-2"},
	}

	pending, err := Pending(items, map[string]AppliedMigration{
		items[0].Name: {Checksum: "checksum-1", Finished: true},
	})
	if err != nil {
		t.Fatalf("find pending migrations: %v", err)
	}
	if len(pending) != 1 || pending[0].Name != items[1].Name {
		t.Fatalf("registered migration would be reapplied: %+v", pending)
	}

	_, err = Pending(items, map[string]AppliedMigration{
		items[0].Name: {Checksum: "different-checksum", Finished: true},
	})
	if err == nil {
		t.Fatal("expected changed migration checksum to fail")
	}
}

func TestPendingRejectsIncompleteMigrationWithoutRetrying(t *testing.T) {
	item := Migration{Name: "20261201090000_first", Checksum: "checksum"}
	_, err := Pending([]Migration{item}, map[string]AppliedMigration{
		item.Name: {Checksum: item.Checksum, Finished: false},
	})
	if err == nil {
		t.Fatal("expected incomplete migration to be rejected")
	}
}

func TestPendingRejectsHistoryWithMissingEarlierMigration(t *testing.T) {
	items := []Migration{
		{Name: "20261201090000_first", Checksum: "checksum-1"},
		{Name: "20261201100000_second", Checksum: "checksum-2"},
		{Name: "20261201110000_third", Checksum: "checksum-3"},
	}

	_, err := Pending(items, map[string]AppliedMigration{
		items[0].Name: {Checksum: items[0].Checksum, Finished: true},
		items[2].Name: {Checksum: items[2].Checksum, Finished: true},
	})
	if err == nil {
		t.Fatal("expected migration history with a gap to fail")
	}
}

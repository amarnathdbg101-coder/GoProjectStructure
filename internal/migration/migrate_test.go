package migration

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestMigrationNamesSortsPairedFiles(t *testing.T) {
	files := fstest.MapFS{
		"000002_add_items.up.sql":      {Data: []byte("CREATE TABLE items (id BIGINT);")},
		"000002_add_items.down.sql":    {Data: []byte("DROP TABLE items;")},
		"000001_create_users.up.sql":   {Data: []byte("CREATE TABLE users (id BIGINT);")},
		"000001_create_users.down.sql": {Data: []byte("DROP TABLE users;")},
		"README.txt":                   {Data: []byte("ignored")},
	}

	names, err := migrationNames(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "000001_create_users.up.sql" || names[1] != "000002_add_items.up.sql" {
		t.Fatalf("unexpected migration order: %v", names)
	}
}

func TestMigrationNamesRejectsMissingDownFile(t *testing.T) {
	files := fstest.MapFS{
		"000001_create_users.up.sql": {Data: []byte("CREATE TABLE users (id BIGINT);")},
	}
	if _, err := migrationNames(files); err == nil {
		t.Fatal("expected missing down migration to be rejected")
	}
}

func TestUpMigrationsFSFiltersDownAndUnpairedSQL(t *testing.T) {
	files := fstest.MapFS{
		"000001_create_users.up.sql":   {Data: []byte("CREATE TABLE users (id BIGINT);")},
		"000001_create_users.down.sql": {Data: []byte("DROP TABLE users;")},
		"unpaired.sql":                 {Data: []byte("SELECT 1;")},
	}

	entries, err := fs.ReadDir(upMigrationsFS{FS: files}, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "000001_create_users.up.sql" {
		t.Fatalf("unexpected up migrations: %v", entries)
	}
}

package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRegisterSQLSourceAddsModuleScripts(t *testing.T) {
	database, err := Open("sqlite", ":memory:", MapSource{"sqlite/core/base.sql": "CORE"})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := database.RegisterSQLSource(MapSource{"sqlite/sitecreator/session.sql": "SITE"}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"sqlite/core/base.sql":           "CORE",
		"sqlite/sitecreator/session.sql": "SITE",
	} {
		got, err := database.SQL(name)
		if err != nil {
			t.Fatalf("SQL(%q): %v", name, err)
		}
		if got != want {
			t.Fatalf("SQL(%q) = %q, want %q", name, got, want)
		}
	}
	if err := database.RegisterSQLSource(nil); err == nil {
		t.Fatal("RegisterSQLSource(nil) must fail")
	}
}

func TestContextMethodsHonorCancellation(t *testing.T) {
	database, err := Open("sqlite", ":memory:", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := database.ExecContext(ctx, "CREATE TABLE context_test (id INTEGER)"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ExecContext error = %v, want context.Canceled", err)
	}
	if _, err := database.QueryContext(ctx, "SELECT 1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("QueryContext error = %v, want context.Canceled", err)
	}
	row, err := database.QueryRowContext(ctx, "SELECT 1")
	if err != nil {
		t.Fatalf("QueryRowContext setup error = %v", err)
	}
	var value int
	if err := row.Scan(&value); !errors.Is(err, context.Canceled) {
		t.Fatalf("QueryRowContext Scan error = %v, want context.Canceled", err)
	}
	if err := database.WithTx(ctx, func(*sql.Tx) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("WithTx error = %v, want context.Canceled", err)
	}
}

func TestWithTxRejectsNilContextAndCallback(t *testing.T) {
	database, err := Open("sqlite", ":memory:", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := database.WithTx(nil, func(*sql.Tx) error { return nil }); err == nil {
		t.Fatal("WithTx(nil, fn) must fail")
	}
	if err := database.WithTx(context.Background(), nil); err == nil {
		t.Fatal("WithTx(ctx, nil) must fail")
	}
}

func TestSQLRejectsAmbiguousModuleScriptNames(t *testing.T) {
	database, err := Open("sqlite", ":memory:", MapSource{"module/shared.sql": "FIRST"})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := database.RegisterSQLSource(MapSource{"module/shared.sql": "SECOND"}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL("module/shared.sql"); err == nil {
		t.Fatal("duplicate script names must not be resolved by registration order")
	}
}

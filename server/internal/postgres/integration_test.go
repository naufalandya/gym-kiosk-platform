//go:build integration

// Integration tests run only against a real PostgreSQL instance and only with
// the `integration` build tag, so the default `go test ./...` never triggers
// them. Run locally with:
//
//	GYMOPS_TEST_DATABASE_URL=postgres://user:pass@localhost:5432/gymops_test?sslmode=disable \
//	  go test -tags=integration ./internal/postgres/...
//
// CI provisions a throwaway postgres service (see .github/workflows/ci.yml).
package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"gymops/server/internal/gym"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("GYMOPS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("GYMOPS_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	store, err := Open(ctx, url)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestMigrationsApplyAndReapplyCleanly(t *testing.T) {
	store := testStore(t)
	// Migrate is idempotent: running it twice must not fail.
	ctx := context.Background()
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("second migrate should be idempotent: %v", err)
	}
}

func TestPlanRoundtripAgainstPostgres(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	code := "IT_PLAN_" + time.Now().Format("150405.000")

	plan := gym.Plan{Code: code, Name: "Integration", DurationDays: 30, PriceIDR: 123_000, Active: true}
	if err := store.SavePlan(ctx, plan); err != nil {
		t.Fatalf("save plan: %v", err)
	}
	got, err := store.GetPlan(ctx, code)
	if err != nil || got.Name != "Integration" || got.DurationDays != 30 || got.PriceIDR != 123_000 || !got.Active {
		t.Fatalf("plan roundtrip mismatch: %+v err=%v", got, err)
	}

	// upsert on conflict
	plan.Active = false
	plan.PriceIDR = 999_000
	if err := store.SavePlan(ctx, plan); err != nil {
		t.Fatalf("upsert plan: %v", err)
	}
	got, err = store.GetPlan(ctx, code)
	if err != nil || got.Active || got.PriceIDR != 999_000 {
		t.Fatalf("plan upsert not persisted: %+v err=%v", got, err)
	}

	plans, err := store.ListPlans(ctx)
	if err != nil {
		t.Fatalf("list plans: %v", err)
	}
	var found bool
	for _, p := range plans {
		if p.Code == code {
			found = true
		}
	}
	if !found {
		t.Fatal("saved plan missing from ListPlans")
	}
}

func TestDocumentVersioningAgainstPostgres(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	code := "it_doc_" + time.Now().Format("150405.000")
	now := time.Now().UTC()

	if err := store.PutDocumentVersion(ctx, gym.Document{Code: code, Version: 1, Title: "T", Body: "v1", Checksum: "a", Active: true, PublishedAt: now}); err != nil {
		t.Fatalf("put v1: %v", err)
	}
	if err := store.PutDocumentVersion(ctx, gym.Document{Code: code, Version: 2, Title: "T", Body: "v2", Checksum: "b", Active: true, PublishedAt: now}); err != nil {
		t.Fatalf("put v2: %v", err)
	}
	latest, found, err := store.GetLatestDocument(ctx, code)
	if err != nil || !found || latest.Version != 2 || latest.Body != "v2" {
		t.Fatalf("latest document mismatch: %+v found=%v err=%v", latest, found, err)
	}

	docs, err := store.ListDocuments(ctx)
	if err != nil {
		t.Fatalf("list documents: %v", err)
	}
	for _, d := range docs {
		if d.Code == code && d.Version != 2 {
			t.Fatalf("ListDocuments should return latest version, got v%d", d.Version)
		}
	}
}

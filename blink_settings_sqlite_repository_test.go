package main

import (
	"context"
	"errors"
	"testing"
)

func TestBlinkSettingsSqliteRepositoryRoundTrip(t *testing.T) {
	ctx := context.Background()
	db, err := NewSqliteDB(":memory:")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	repo := NewBlinkSettingsSqliteRepository(db)

	// migration must be safe to run on every start
	for range 2 {
		if err := repo.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := repo.Load(ctx); !errors.Is(err, errBlinkSettingsNotFound) {
		t.Fatalf("expected no stored settings yet, got %v", err)
	}

	updated := BlinkSettings{
		EyeCloseThreshold:    0.8,
		EyeOpenThreshold:     0.4,
		BlinkTimeoutMs:       900,
		BlinkReminderEnabled: true,
	}

	// the second save rewrites the single row instead of adding one
	for _, settings := range []BlinkSettings{
		{EyeCloseThreshold: 0.7, EyeOpenThreshold: 0.3, BlinkTimeoutMs: 2500, BlinkReminderEnabled: false},
		updated,
	} {
		if err := repo.Save(ctx, settings); err != nil {
			t.Fatal(err)
		}
	}

	got, err := repo.Load(ctx)

	if err != nil {
		t.Fatal(err)
	}

	if got != updated {
		t.Fatalf("expected %+v, got %+v", updated, got)
	}

	var rows int

	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+blinkSettingsTable).Scan(&rows); err != nil {
		t.Fatal(err)
	}

	if rows != 1 {
		t.Fatalf("expected a single settings row, got %d", rows)
	}
}

func TestBlinkSettingsSqliteRepositoryMigratesOldTable(t *testing.T) {
	ctx := context.Background()
	db, err := NewSqliteDB(":memory:")

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	// the single row an older app version shipped, without the reminder toggle
	if _, err := db.ExecContext(ctx, `CREATE TABLE blink_settings (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		eye_close_threshold REAL NOT NULL,
		eye_open_threshold REAL NOT NULL,
		blink_timeout_ms INTEGER NOT NULL
	)`); err != nil {
		t.Fatal(err)
	}

	if _, err := db.ExecContext(ctx, `INSERT INTO blink_settings (id, eye_close_threshold, eye_open_threshold, blink_timeout_ms)
		VALUES (1, 0.8, 0.3, 2000)`); err != nil {
		t.Fatal(err)
	}

	repo := NewBlinkSettingsSqliteRepository(db)

	// migration must be safe to run on every start
	for range 2 {
		if err := repo.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}

	got, err := repo.Load(ctx)

	if err != nil {
		t.Fatal(err)
	}

	// the stored values survive and the new column defaults to enabled
	if got.EyeCloseThreshold != 0.8 || got.EyeOpenThreshold != 0.3 || got.BlinkTimeoutMs != 2000 {
		t.Fatalf("expected the old values to survive, got %+v", got)
	}

	if !got.BlinkReminderEnabled {
		t.Fatalf("expected the reminder to default to enabled, got %+v", got)
	}
}

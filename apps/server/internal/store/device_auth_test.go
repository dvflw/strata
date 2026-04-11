package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/store"
)

func TestCreateDeviceCode(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	code, err := db.Store.CreateDeviceCode(ctx, 15*time.Minute)
	if err != nil {
		t.Fatalf("CreateDeviceCode failed: %v", err)
	}

	if len(code.DeviceCode) != 64 {
		t.Errorf("expected 64-char device_code, got %d", len(code.DeviceCode))
	}
	if len(code.UserCode) != 9 || code.UserCode[4] != '-' {
		t.Errorf("expected user_code like ABCD-EFGH, got %q", code.UserCode)
	}
	if code.ExpiresAt.Before(time.Now()) {
		t.Error("ExpiresAt should be in the future")
	}
}

func TestConsumeDeviceAccessTokenPending(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	code, err := db.Store.CreateDeviceCode(ctx, 15*time.Minute)
	if err != nil {
		t.Fatalf("CreateDeviceCode failed: %v", err)
	}

	_, err = db.Store.ConsumeDeviceAccessToken(ctx, code.DeviceCode)
	if !errors.Is(err, store.ErrAuthorizationPending) {
		t.Errorf("expected ErrAuthorizationPending, got %v", err)
	}
}

func TestApproveAndConsume(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	code, err := db.Store.CreateDeviceCode(ctx, 15*time.Minute)
	if err != nil {
		t.Fatalf("CreateDeviceCode failed: %v", err)
	}

	if err := db.Store.ApproveDeviceCode(ctx, code.UserCode, "user-1", 30*24*time.Hour); err != nil {
		t.Fatalf("ApproveDeviceCode failed: %v", err)
	}

	token, err := db.Store.ConsumeDeviceAccessToken(ctx, code.DeviceCode)
	if err != nil {
		t.Fatalf("ConsumeDeviceAccessToken failed: %v", err)
	}
	if len(token) != 64 {
		t.Errorf("expected 64-char access_token, got %d", len(token))
	}

	// The CLI session should now be looked up via LookupSession.
	userID, err := db.Store.LookupSession(ctx, token)
	if err != nil {
		t.Fatalf("LookupSession failed: %v", err)
	}
	if userID != "user-1" {
		t.Errorf("expected user-1, got %q", userID)
	}
}

func TestApproveDeviceCodeInvalid(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	err := db.Store.ApproveDeviceCode(ctx, "BOGUS-CODE", "user-1", 30*24*time.Hour)
	if err == nil {
		t.Error("expected error for invalid user_code, got nil")
	}
}

func TestExpiredDeviceCode(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	code, err := db.Store.CreateDeviceCode(ctx, 15*time.Minute)
	if err != nil {
		t.Fatalf("CreateDeviceCode failed: %v", err)
	}

	// Forcibly expire it.
	_, err = db.Pool.Exec(ctx,
		`UPDATE device_codes SET expires_at = NOW() - INTERVAL '1 second' WHERE device_code = $1`,
		code.DeviceCode,
	)
	if err != nil {
		t.Fatalf("expire update failed: %v", err)
	}

	_, err = db.Store.ConsumeDeviceAccessToken(ctx, code.DeviceCode)
	if !errors.Is(err, store.ErrDeviceCodeExpired) {
		t.Errorf("expected ErrDeviceCodeExpired, got %v", err)
	}
}

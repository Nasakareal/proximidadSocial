package services

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
)

const BetaTesterRole = "beta_tester"

var ErrBetaTesterInactive = errors.New("cuenta de prueba inactiva o expirada")

type BetaTester struct {
	UserID            int64      `json:"user_id"`
	IsActive          bool       `json:"is_active"`
	ExpiresAt         *time.Time `json:"expires_at"`
	ActivityLimit     int64      `json:"activity_limit"`
	StorageLimitBytes int64      `json:"storage_limit_bytes"`
}

func BetaTesterForUser(ctx context.Context, userID int64) (*BetaTester, error) {
	record, err := db.SelectOne[BetaTester](ctx, `
		SELECT bt.user_id, bt.is_active, bt.expires_at, bt.activity_limit, bt.storage_limit_bytes
		FROM beta_testers bt
		JOIN role_user ru ON ru.user_id=bt.user_id
		JOIN roles r ON r.id=ru.role_id
		WHERE bt.user_id=? AND r.name=?
		LIMIT 1
	`, userID, BetaTesterRole)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func ActiveBetaTester(ctx context.Context, userID int64) (*BetaTester, error) {
	record, err := BetaTesterForUser(ctx, userID)
	if err != nil || record == nil {
		return record, err
	}
	if !record.IsActive || record.ExpiresAt == nil || !record.ExpiresAt.After(time.Now()) {
		return nil, ErrBetaTesterInactive
	}
	return record, nil
}

func IsBetaTester(ctx context.Context, userID int64) (bool, error) {
	record, err := BetaTesterForUser(ctx, userID)
	return record != nil, err
}

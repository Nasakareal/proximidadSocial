package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"

	"app/models"

	"go.laravel.com/db"
)

const MobileTokenLifetime = 7 * 24 * 60 * 60

var ErrInvalidToken = errors.New("token invalido o expirado")
var ErrInvalidDevice = errors.New("dispositivo invalido")
var ErrMobileAccessDenied = errors.New("acceso movil no autorizado")

type MobileDevice struct {
	Name       string
	DeviceID   string
	Platform   string
	AppVersion string
	IPAddress  string
	UserAgent  string
}

func GenerateToken() (string, error) {
	random := make([]byte, 32)

	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	return hex.EncodeToString(random), nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func CreateMobileToken(
	ctx context.Context,
	userID int64,
	device MobileDevice,
) (string, error) {
	device.Name = strings.TrimSpace(device.Name)
	device.DeviceID = strings.TrimSpace(device.DeviceID)
	device.Platform = strings.ToLower(strings.TrimSpace(device.Platform))
	device.AppVersion = strings.TrimSpace(device.AppVersion)

	if device.Name == "" ||
		device.DeviceID == "" ||
		utf8.RuneCountInString(device.Name) > 150 ||
		utf8.RuneCountInString(device.DeviceID) > 150 ||
		utf8.RuneCountInString(device.AppVersion) > 30 ||
		utf8.RuneCountInString(device.IPAddress) > 45 {
		return "", ErrInvalidDevice
	}

	if device.Platform != "android" && device.Platform != "ios" {
		return "", ErrInvalidDevice
	}

	token, err := GenerateToken()

	if err != nil {
		return "", err
	}

	result, err := db.Exec(ctx, `
		INSERT INTO personal_access_tokens (
			user_id,
			name,
			token,
			device_id,
			platform,
			app_version,
			ip_address,
			user_agent,
			expires_at,
			created_at,
			updated_at
		)
		SELECT
			u.id,
			?,
			?,
			?,
			?,
			NULLIF(?, ''),
			NULLIF(?, ''),
			NULLIF(?, ''),
			DATE_ADD(NOW(), INTERVAL 7 DAY),
			NOW(),
			NOW()
		FROM users u
		INNER JOIN role_user ru ON ru.user_id = u.id
		INNER JOIN roles r ON r.id = ru.role_id
		WHERE u.id = ?
		AND r.is_active = 1
		AND (r.name <> 'beta_tester' OR EXISTS (
			SELECT 1 FROM beta_testers bt
			WHERE bt.user_id=u.id AND bt.is_active=1 AND bt.expires_at > NOW()
		))
	`,
		device.Name,
		HashToken(token),
		device.DeviceID,
		device.Platform,
		device.AppVersion,
		device.IPAddress,
		device.UserAgent,
		userID,
	)

	if err != nil {
		return "", err
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return "", err
	}

	if affected != 1 {
		return "", ErrMobileAccessDenied
	}

	return token, nil
}

func AuthenticateMobileToken(
	ctx context.Context,
	token string,
) (*models.PersonalAccessToken, error) {
	if len(token) != 64 {
		return nil, ErrInvalidToken
	}

	if _, err := hex.DecodeString(token); err != nil {
		return nil, ErrInvalidToken
	}

	record, err := db.SelectOne[models.PersonalAccessToken](ctx, `
		SELECT t.*
		FROM personal_access_tokens t
		INNER JOIN users u ON u.id = t.user_id
		INNER JOIN role_user ru ON ru.user_id = u.id
		INNER JOIN roles r ON r.id = ru.role_id
		WHERE t.token = ?
		AND t.revoked_at IS NULL
		AND t.expires_at > NOW()
		AND r.is_active = 1
		AND (r.name <> 'beta_tester' OR EXISTS (
			SELECT 1 FROM beta_testers bt
			WHERE bt.user_id=u.id AND bt.is_active=1 AND bt.expires_at > NOW()
		))
		LIMIT 1
	`, HashToken(token))

	if db.IsNotFound(err) {
		return nil, ErrInvalidToken
	}

	if err != nil {
		return nil, err
	}

	_, err = db.Exec(ctx, `
		UPDATE personal_access_tokens
		SET last_used_at = NOW()
		WHERE id = ?
		AND revoked_at IS NULL
		AND (
			last_used_at IS NULL
			OR last_used_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE)
		)
	`, record.ID)

	if err != nil {
		return nil, err
	}

	return &record, nil
}

func RevokeMobileToken(
	ctx context.Context,
	tokenID int64,
	userID int64,
) error {
	_, err := db.Exec(ctx, `
		UPDATE personal_access_tokens
		SET revoked_at = NOW(),
			updated_at = NOW()
		WHERE id = ?
		AND user_id = ?
		AND revoked_at IS NULL
	`, tokenID, userID)

	return err
}

func RevokeAllMobileTokens(
	ctx context.Context,
	userID int64,
) error {
	_, err := db.Exec(ctx, `
		UPDATE personal_access_tokens
		SET revoked_at = NOW(),
			updated_at = NOW()
		WHERE user_id = ?
		AND revoked_at IS NULL
	`, userID)

	return err
}

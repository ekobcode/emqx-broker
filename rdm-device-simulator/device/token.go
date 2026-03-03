package device

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("RDM_SUPER_SECRET_SYSTEM_CODE")

type Token struct {
	Raw             string
	Expiration      time.Time
	TimerHours      int
	ContractExpiry  string
	DeviceSignature string
}

type TokenClaims struct {
	DeviceID        string `json:"device_id"`
	IMEI            string `json:"imei"`
	DeviceSignature string `json:"device_signature,omitempty"`
	TimerHours      int    `json:"timer_hours"`
	ContractExpiry  string `json:"contract_expiry"`
	jwt.RegisteredClaims
}

func SetSecretKey(secret string) {
	if strings.TrimSpace(secret) != "" {
		secretKey = []byte(secret)
	}
}

func ValidateToken(rawToken string, deviceID string, imei string, expectedSignature string, requireSignature bool) (*Token, error) {

	token, err := jwt.ParseWithClaims(rawToken, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// FIXED: Proper error return
	if claims.DeviceID != deviceID || claims.IMEI != imei {
		return nil, fmt.Errorf("device binding mismatch")
	}
	if requireSignature {
		if claims.DeviceSignature == "" {
			return nil, fmt.Errorf("missing device signature claim")
		}
		if claims.DeviceSignature != expectedSignature {
			return nil, fmt.Errorf("device signature mismatch")
		}
	}

	exp := claims.ExpiresAt.Time

	return &Token{
		Raw:             rawToken,
		Expiration:      exp,
		TimerHours:      claims.TimerHours,
		ContractExpiry:  claims.ContractExpiry,
		DeviceSignature: claims.DeviceSignature,
	}, nil
}

package device

import (
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"sync"
	"time"
)

type DeviceState string

const (
	StateON  DeviceState = "ON"
	StateOFF DeviceState = "OFF"
)

type Device struct {
	DeviceID  string
	IMEI      string
	Signature string

	State  DeviceState
	Token  *Token
	Online bool

	EmergencyUsed     bool
	EmergencyDuration time.Duration

	// GPS
	Latitude  float64
	Longitude float64
	SpeedKPH  float64

	TokenExpiredNotified bool
	PendingSafeDisable   bool
	LastWarningAt        time.Time
	LastWarningBand      string
	MaintenanceMode      bool
	MaintenanceStartedAt time.Time

	mu sync.Mutex
}

func NewDevice(id, imei string, signature string, emergencyDuration time.Duration) *Device {
	if signature == "" {
		signature = buildSignature(id, imei)
	}
	if emergencyDuration <= 0 {
		emergencyDuration = 5 * time.Minute
	}

	return &Device{
		DeviceID:          id,
		IMEI:              imei,
		Signature:         signature,
		State:             StateON,
		Online:            true,
		EmergencyDuration: emergencyDuration,

		Latitude:  -6.2 + rand.Float64(),
		Longitude: 106.8 + rand.Float64(),
	}
}

func buildSignature(deviceID string, imei string) string {
	sum := sha256.Sum256([]byte(deviceID + "|" + imei))
	return hex.EncodeToString(sum[:8])
}

func (d *Device) remainingDurationLocked() time.Duration {
	if d.Token == nil {
		return 0
	}

	remaining := time.Until(d.Token.Expiration)
	if d.MaintenanceMode && !d.MaintenanceStartedAt.IsZero() {
		remaining += time.Since(d.MaintenanceStartedAt)
	}
	return remaining
}

func (d *Device) SetMaintenanceMode(enable bool) (bool, string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if enable {
		if d.MaintenanceMode {
			return false, "maintenance mode already enabled"
		}
		d.MaintenanceMode = true
		d.MaintenanceStartedAt = time.Now()
		return true, "maintenance mode enabled"
	}

	if !d.MaintenanceMode {
		return false, "maintenance mode already disabled"
	}

	if d.Token != nil && !d.MaintenanceStartedAt.IsZero() {
		d.Token.Expiration = d.Token.Expiration.Add(time.Since(d.MaintenanceStartedAt))
	}

	d.MaintenanceMode = false
	d.MaintenanceStartedAt = time.Time{}
	return true, "maintenance mode disabled"
}

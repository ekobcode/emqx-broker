package device

import (
	"fmt"
	"time"
)

func (d *Device) ActivateToken(tokenString string) error {
	return d.activateToken(tokenString, "", false)
}

func (d *Device) ActivateTokenOffline(tokenString string, signature string) error {
	return d.activateToken(tokenString, signature, true)
}

func (d *Device) activateToken(tokenString string, signature string, requireSignature bool) error {

	d.mu.Lock()
	defer d.mu.Unlock()

	if requireSignature && signature != d.Signature {
		return fmt.Errorf("invalid manual signature")
	}

	token, err := ValidateToken(tokenString, d.DeviceID, d.IMEI, d.Signature, requireSignature)
	if err != nil {
		return fmt.Errorf("invalid token: %v", err)
	}

	d.Token = token
	d.State = StateON
	if d.MaintenanceMode {
		d.MaintenanceStartedAt = time.Now()
	}
	d.TokenExpiredNotified = false
	d.PendingSafeDisable = false
	d.LastWarningAt = time.Time{}
	d.LastWarningBand = ""

	fmt.Println("Device Activated Successfully")
	return nil
}

func (d *Device) AutoDisableCheck() (string, string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.Token == nil {
		return "", ""
	}
	if d.remainingDurationLocked() > 0 {
		return "", ""
	}

	if d.State == StateOFF {
		fmt.Println("Auto disabling device safely...")
		d.Token = nil
		d.TokenExpiredNotified = false
		d.PendingSafeDisable = false
		return "AUTO_DISABLED", "Token expired and unit safely disabled while OFF state"
	}

	if !d.TokenExpiredNotified {
		d.TokenExpiredNotified = true
		return "TOKEN_EXPIRED", "Your token has expired. Please contact Trakindo"
	}

	if !d.PendingSafeDisable {
		d.PendingSafeDisable = true
		return "SAFE_DISABLE_WAITING_OFF", "Token expired but auto-disable waits for OFF state"
	}

	return "", ""
}

package device

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	mqttpkg "rdm-device-simulator/mqtt"
)

type commandMessage struct {
	Action          string `json:"action"`
	DurationMinutes int    `json:"duration_minutes,omitempty"`
}

type tokenMessage struct {
	Token     string `json:"token"`
	Mode      string `json:"mode"` // AUTO | MANUAL
	Signature string `json:"signature,omitempty"`
}

func (d *Device) StartSimulation(mqttClient *mqttpkg.Client) {

	heartbeatTicker := time.NewTicker(10 * time.Second)
	gpsTicker := time.NewTicker(5 * time.Second)
	defer heartbeatTicker.Stop()
	defer gpsTicker.Stop()

	commandTopic := fmt.Sprintf("rdm/device/%s/command", d.DeviceID)
	tokenTopic := fmt.Sprintf("rdm/device/%s/token", d.DeviceID)

	if err := mqttClient.Subscribe(commandTopic, func(_ string, payload string) {
		d.handleCommand(payload, mqttClient)
	}); err != nil {
		log.Printf("failed to subscribe command topic: %v", err)
	}

	if err := mqttClient.Subscribe(tokenTopic, func(_ string, payload string) {
		d.handleToken(payload, mqttClient)
	}); err != nil {
		log.Printf("failed to subscribe token topic: %v", err)
	}

	for {
		select {

		case <-heartbeatTicker.C:
			d.publishHeartbeat(mqttClient)
			d.checkTokenAlerts(mqttClient)
			if alertType, msg := d.AutoDisableCheck(); alertType != "" {
				d.publishAlert(mqttClient, alertType, msg)
			}

		case <-gpsTicker.C:
			d.simulateGPS()
		}
	}
}

func (d *Device) publishHeartbeat(mqttClient *mqttpkg.Client) {

	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.Online {
		return
	}

	remaining := 0
	if d.Token != nil {
		remaining = int(d.remainingDurationLocked().Hours())
	}

	payload := map[string]interface{}{
		"device_id":      d.DeviceID,
		"state":          d.State,
		"online":         d.Online,
		"maintenance":    d.MaintenanceMode,
		"lat":            d.Latitude,
		"lon":            d.Longitude,
		"speed_kph":      d.SpeedKPH,
		"remaining_hrs":  remaining,
		"signature_hint": d.Signature,
		"timestamp":      time.Now(),
	}

	data, _ := json.Marshal(payload)

	topic := fmt.Sprintf("rdm/device/%s/status", d.DeviceID)
	mqttClient.Publish(topic, string(data))
}

func (d *Device) simulateGPS() {

	d.mu.Lock()
	defer d.mu.Unlock()

	if d.State == StateOFF {
		d.SpeedKPH = 0
		return
	}

	d.Latitude += (rand.Float64() - 0.5) * 0.001
	d.Longitude += (rand.Float64() - 0.5) * 0.001
	d.SpeedKPH = 5 + rand.Float64()*35
}

func (d *Device) checkTokenAlerts(mqttClient *mqttpkg.Client) {

	d.mu.Lock()
	defer d.mu.Unlock()

	if d.Token == nil {
		return
	}

	remaining := d.remainingDurationLocked().Hours()
	if remaining <= 0 {
		return
	}

	var (
		band     string
		interval time.Duration
	)

	switch {
	case remaining <= 24:
		band = "24_HOURS_WARNING"
		interval = 1 * time.Hour
	case remaining <= 36:
		band = "36_HOURS_WARNING"
		interval = 6 * time.Hour
	case remaining <= 48:
		band = "48_HOURS_WARNING"
		interval = 12 * time.Hour
	default:
		return
	}

	shouldSend := d.LastWarningAt.IsZero() || d.LastWarningBand != band || time.Since(d.LastWarningAt) >= interval
	if !shouldSend {
		return
	}

	d.LastWarningAt = time.Now()
	d.LastWarningBand = band
	message := fmt.Sprintf("Token expires in %.1f hours", remaining)
	d.publishAlert(mqttClient, band, message)
}

func (d *Device) publishAlert(mqttClient *mqttpkg.Client, alertType string, message string) {

	payload := map[string]interface{}{
		"device_id": d.DeviceID,
		"alert":     alertType,
		"message":   message,
		"time":      time.Now(),
	}

	data, _ := json.Marshal(payload)

	topic := fmt.Sprintf("rdm/device/%s/alert", d.DeviceID)
	mqttClient.Publish(topic, string(data))
}

func (d *Device) handleCommand(rawPayload string, mqttClient *mqttpkg.Client) {
	var cmd commandMessage
	if err := json.Unmarshal([]byte(rawPayload), &cmd); err != nil {
		d.publishAlert(mqttClient, "INVALID_COMMAND_PAYLOAD", err.Error())
		return
	}

	switch strings.ToUpper(cmd.Action) {
	case "ENABLE":
		d.mu.Lock()
		d.State = StateON
		d.mu.Unlock()
		d.publishAlert(mqttClient, "DEVICE_ENABLED", "Device enabled by command")
	case "DISABLE":
		d.mu.Lock()
		d.State = StateOFF
		d.mu.Unlock()
		d.publishAlert(mqttClient, "DEVICE_DISABLED", "Device disabled by command")
	case "SET_ONLINE":
		d.mu.Lock()
		d.Online = true
		d.mu.Unlock()
		d.publishAlert(mqttClient, "DEVICE_ONLINE", "Device connection set to online")
	case "SET_OFFLINE":
		d.mu.Lock()
		d.Online = false
		d.mu.Unlock()
		d.publishAlert(mqttClient, "DEVICE_OFFLINE", "Device connection set to offline")
	case "EMERGENCY_POWER_ON":
		duration := d.EmergencyDuration
		if cmd.DurationMinutes > 0 {
			duration = time.Duration(cmd.DurationMinutes) * time.Minute
		}
		d.EmergencyPowerOn(duration)
		d.publishAlert(mqttClient, "EMERGENCY_POWER_ON", "Emergency power activated")
	case "MAINTENANCE_ON":
		changed, msg := d.SetMaintenanceMode(true)
		if changed {
			d.publishAlert(mqttClient, "MAINTENANCE_MODE_ON", msg)
		} else {
			d.publishAlert(mqttClient, "MAINTENANCE_MODE_INFO", msg)
		}
	case "MAINTENANCE_OFF":
		changed, msg := d.SetMaintenanceMode(false)
		if changed {
			d.publishAlert(mqttClient, "MAINTENANCE_MODE_OFF", msg)
		} else {
			d.publishAlert(mqttClient, "MAINTENANCE_MODE_INFO", msg)
		}
	default:
		d.publishAlert(mqttClient, "UNKNOWN_COMMAND", cmd.Action)
	}

	d.publishHeartbeat(mqttClient)
}

func (d *Device) handleToken(rawPayload string, mqttClient *mqttpkg.Client) {
	var req tokenMessage
	if err := json.Unmarshal([]byte(rawPayload), &req); err != nil {
		d.publishAlert(mqttClient, "INVALID_TOKEN_PAYLOAD", err.Error())
		return
	}
	if req.Token == "" {
		d.publishAlert(mqttClient, "TOKEN_ACTIVATION_FAILED", "token is required")
		return
	}

	d.mu.Lock()
	online := d.Online
	d.mu.Unlock()

	mode := strings.ToUpper(req.Mode)
	if mode == "" {
		mode = "AUTO"
	}

	var err error
	switch mode {
	case "AUTO":
		if !online {
			d.publishAlert(mqttClient, "TOKEN_ACTIVATION_FAILED", "device is offline for auto activation")
			return
		}
		err = d.ActivateToken(req.Token)
	case "MANUAL", "OFFLINE":
		err = d.ActivateTokenOffline(req.Token, req.Signature)
	default:
		d.publishAlert(mqttClient, "TOKEN_ACTIVATION_FAILED", "unknown activation mode")
		return
	}

	if err != nil {
		d.publishAlert(mqttClient, "TOKEN_ACTIVATION_FAILED", err.Error())
		return
	}

	d.publishAlert(mqttClient, "TOKEN_ACTIVATED", fmt.Sprintf("Token activated via %s mode", mode))
	d.publishHeartbeat(mqttClient)
}

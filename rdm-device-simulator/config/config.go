package config

import (
	"os"
	"strconv"
)

type Config struct {
	MQTTBroker       string
	MQTTPort         string
	MQTTUser         string
	MQTTPass         string
	ClientID         string
	DeviceID         string
	DeviceIMEI       string
	DeviceSignature  string
	EmergencyMinutes int
	SystemSecret     string
}

func Load() *Config {

	return &Config{
		MQTTBroker:       getEnv("MQTT_BROKER", "tcp://localhost"),
		MQTTPort:         getEnv("MQTT_PORT", "1883"),
		MQTTUser:         getEnv("MQTT_USER", ""),
		MQTTPass:         getEnv("MQTT_PASS", ""),
		ClientID:         getEnv("CLIENT_ID", "rdm-device-001"),
		DeviceID:         getEnv("DEVICE_ID", "DEV-001"),
		DeviceIMEI:       getEnv("DEVICE_IMEI", "IMEI-000001"),
		DeviceSignature:  getEnv("DEVICE_SIGNATURE", ""),
		EmergencyMinutes: getEnvInt("EMERGENCY_MINUTES", 5),
		SystemSecret:     getEnv("SYSTEM_SECRET", "RDM_SUPER_SECRET_SYSTEM_CODE"),
	}
}

func getEnv(key, fallback string) string {
	if val, exists := os.LookupEnv(key); exists {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val, exists := os.LookupEnv(key)
	if !exists || val == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return parsed
}

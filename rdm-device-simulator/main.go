package main

import (
	"fmt"
	"math/rand"
	"time"

	"rdm-device-simulator/config"
	"rdm-device-simulator/device"
	"rdm-device-simulator/mqtt"
)

func main() {

	rand.Seed(time.Now().UnixNano())

	cfg := config.Load()
	device.SetSecretKey(cfg.SystemSecret)

	mqttClient := mqtt.New(cfg)

	dev := device.NewDevice(
		cfg.DeviceID,
		cfg.DeviceIMEI,
		cfg.DeviceSignature,
		time.Duration(cfg.EmergencyMinutes)*time.Minute,
	)

	dev.Token = &device.Token{
		Expiration: time.Now().Add(time.Duration(rand.Intn(72)) * time.Hour),
	}

	go dev.StartSimulation(mqttClient)
	go dev.StartLocalCLI(mqttClient)

	fmt.Printf("Device Simulator Running for %s (signature: %s)\n", cfg.DeviceID, dev.Signature)
	select {}
}

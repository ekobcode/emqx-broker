package device

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	mqttpkg "rdm-device-simulator/mqtt"
)

func (d *Device) StartLocalCLI(mqttClient *mqttpkg.Client) {
	scanner := bufio.NewScanner(os.Stdin)
	printCLIHelp()

	for {
		fmt.Print("device-cli> ")
		if !scanner.Scan() {
			return
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmd := strings.ToLower(parts[0])

		switch cmd {
		case "help":
			printCLIHelp()
		case "status":
			d.printStatus()
		case "activate_offline":
			if len(parts) < 3 {
				fmt.Println("usage: activate_offline <signature> <jwt>")
				continue
			}
			signature := parts[1]
			token := parts[2]
			if err := d.ActivateTokenOffline(token, signature); err != nil {
				fmt.Printf("offline activation failed: %v\n", err)
				d.publishAlert(mqttClient, "TOKEN_ACTIVATION_FAILED", err.Error())
				continue
			}
			fmt.Println("offline activation success")
			d.publishAlert(mqttClient, "TOKEN_ACTIVATED", "Token activated via MANUAL local CLI")
			d.publishHeartbeat(mqttClient)
		case "activate_auto":
			if len(parts) < 2 {
				fmt.Println("usage: activate_auto <jwt>")
				continue
			}
			token := parts[1]
			if err := d.ActivateToken(token); err != nil {
				fmt.Printf("auto activation failed: %v\n", err)
				d.publishAlert(mqttClient, "TOKEN_ACTIVATION_FAILED", err.Error())
				continue
			}
			fmt.Println("auto activation success")
			d.publishAlert(mqttClient, "TOKEN_ACTIVATED", "Token activated via AUTO local CLI")
			d.publishHeartbeat(mqttClient)
		case "set_online":
			d.mu.Lock()
			d.Online = true
			d.mu.Unlock()
			fmt.Println("device set to online")
			d.publishAlert(mqttClient, "DEVICE_ONLINE", "Device connection set to online from local CLI")
			d.publishHeartbeat(mqttClient)
		case "set_offline":
			d.mu.Lock()
			d.Online = false
			d.mu.Unlock()
			fmt.Println("device set to offline")
			d.publishAlert(mqttClient, "DEVICE_OFFLINE", "Device connection set to offline from local CLI")
		case "maintenance_on":
			changed, msg := d.SetMaintenanceMode(true)
			fmt.Println(msg)
			if changed {
				d.publishAlert(mqttClient, "MAINTENANCE_MODE_ON", msg)
				d.publishHeartbeat(mqttClient)
			}
		case "maintenance_off":
			changed, msg := d.SetMaintenanceMode(false)
			fmt.Println(msg)
			if changed {
				d.publishAlert(mqttClient, "MAINTENANCE_MODE_OFF", msg)
				d.publishHeartbeat(mqttClient)
			}
		case "enable":
			d.mu.Lock()
			d.State = StateON
			d.mu.Unlock()
			fmt.Println("device state set to ON")
			d.publishAlert(mqttClient, "DEVICE_ENABLED", "Device enabled from local CLI")
			d.publishHeartbeat(mqttClient)
		case "disable":
			d.mu.Lock()
			d.State = StateOFF
			d.mu.Unlock()
			fmt.Println("device state set to OFF")
			d.publishAlert(mqttClient, "DEVICE_DISABLED", "Device disabled from local CLI")
			d.publishHeartbeat(mqttClient)
		case "emergency":
			duration := d.EmergencyDuration
			if len(parts) >= 2 {
				minutes, err := strconv.Atoi(parts[1])
				if err != nil || minutes <= 0 {
					fmt.Println("usage: emergency <minutes>")
					continue
				}
				duration = time.Duration(minutes) * time.Minute
			}
			d.EmergencyPowerOn(duration)
			d.publishAlert(mqttClient, "EMERGENCY_POWER_ON", "Emergency power activated from local CLI")
			d.publishHeartbeat(mqttClient)
		case "heartbeat":
			d.publishHeartbeat(mqttClient)
			fmt.Println("heartbeat sent")
		case "exit":
			fmt.Println("local CLI stopped")
			return
		default:
			fmt.Printf("unknown command: %s (type 'help')\n", cmd)
		}
	}
}

func (d *Device) printStatus() {
	d.mu.Lock()
	defer d.mu.Unlock()

	remainingHours := 0.0
	if d.Token != nil {
		remainingHours = d.remainingDurationLocked().Hours()
	}

	fmt.Printf(
		"device_id=%s state=%s online=%t maintenance=%t remaining_hours=%.2f emergency_used=%t lat=%.6f lon=%.6f speed_kph=%.2f\n",
		d.DeviceID,
		d.State,
		d.Online,
		d.MaintenanceMode,
		remainingHours,
		d.EmergencyUsed,
		d.Latitude,
		d.Longitude,
		d.SpeedKPH,
	)
}

func printCLIHelp() {
	fmt.Println("Local CLI commands:")
	fmt.Println("  help")
	fmt.Println("  status")
	fmt.Println("  activate_offline <signature> <jwt>")
	fmt.Println("  activate_auto <jwt>")
	fmt.Println("  set_online")
	fmt.Println("  set_offline")
	fmt.Println("  maintenance_on")
	fmt.Println("  maintenance_off")
	fmt.Println("  enable")
	fmt.Println("  disable")
	fmt.Println("  emergency [minutes]")
	fmt.Println("  heartbeat")
	fmt.Println("  exit")
}

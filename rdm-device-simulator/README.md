# RDM Device Simulator

Simulator ini menjalankan device RDM berbasis MQTT dengan fitur:
- heartbeat status + GPS
- token activation (`AUTO` dan `MANUAL`/offline)
- token expiration warning (48/36/24 jam, frekuensi meningkat)
- safe auto-disable (hanya disable saat state `OFF`)
- emergency power on (one-time use)

## MQTT Topics

- `rdm/device/{deviceId}/command`
- `rdm/device/{deviceId}/status`
- `rdm/device/{deviceId}/token`
- `rdm/device/{deviceId}/alert`

## Command Payload

```json
{"action":"ENABLE"}
{"action":"DISABLE"}
{"action":"SET_ONLINE"}
{"action":"SET_OFFLINE"}
{"action":"EMERGENCY_POWER_ON","duration_minutes":5}
```

## Token Payload

Auto / online:

```json
{"token":"<jwt>","mode":"AUTO"}
```

Manual / offline (wajib signature):

```json
{"token":"<jwt>","mode":"MANUAL","signature":"<device_signature>"}
```

## Konfigurasi `.env`

Variabel utama:
- `MQTT_BROKER`
- `MQTT_PORT`
- `CLIENT_ID`
- `DEVICE_ID`
- `DEVICE_IMEI`
- `DEVICE_SIGNATURE` (opsional, kosongkan untuk auto-generate)
- `EMERGENCY_MINUTES`
- `SYSTEM_SECRET`

## Menjalankan 3 Simulator (Podman)

`podman-compose.yml` sudah berisi 3 device:
- `DEV-001`
- `DEV-002`
- `DEV-003`

Jalankan:

```bash
podman-compose up -d --build
podman-compose ps
podman-compose logs -f rdm-device-simulator-01
```

## Skenario Simulasi End-to-End (Offline Activation -> Check Status -> Emergency)

### 1) Monitor status dan alert

Buka terminal subscriber:

```bash
mosquitto_sub -h localhost -p 1883 -t 'rdm/device/DEV-001/status' -v
```

```bash
mosquitto_sub -h localhost -p 1883 -t 'rdm/device/DEV-001/alert' -v
```

### 2) Simulasikan device offline

```bash
mosquitto_pub -h localhost -p 1883 -t 'rdm/device/DEV-001/command' -m '{"action":"SET_OFFLINE"}'
```

### 3) Ambil signature device dari log

```bash
podman-compose logs rdm-device-simulator-01 | tail -n 20
```

Cari baris:

```text
Device Simulator Running for DEV-001 (signature: <value>)
```

### 4) Generate JWT token untuk DEV-001

Buat file `/tmp/gen_token.go`:

```go
package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	secret := []byte("RDM_SUPER_SECRET_SYSTEM_CODE")
	claims := jwt.MapClaims{
		"device_id":        "DEV-001",
		"imei":             "IMEI-000001",
		"device_signature": "<PASTE_SIGNATURE_DARI_LOG>",
		"timer_hours":      72,
		"contract_expiry":  "2026-12-31",
		"exp":              time.Now().Add(72 * time.Hour).Unix(),
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := t.SignedString(secret)
	if err != nil {
		panic(err)
	}
	fmt.Println(s)
}
```

Jalankan:

```bash
go run /tmp/gen_token.go
```

Copy output JWT.

### 5) Aktivasi token via offline/manual

```bash
mosquitto_pub -h localhost -p 1883 -t 'rdm/device/DEV-001/token' -m '{"token":"<JWT_OUTPUT>","mode":"MANUAL","signature":"<PASTE_SIGNATURE_DARI_LOG>"}'
```

Cek topic `alert` untuk event `TOKEN_ACTIVATED`.

### 6) Check status setelah aktivasi

Set online lagi agar heartbeat terkirim:

```bash
mosquitto_pub -h localhost -p 1883 -t 'rdm/device/DEV-001/command' -m '{"action":"SET_ONLINE"}'
```

Lihat topic `status`: field penting `state`, `remaining_hrs`, `speed_kph`, `online`.

### 7) Emergency Power ON (input dari device)

```bash
mosquitto_pub -h localhost -p 1883 -t 'rdm/device/DEV-001/command' -m '{"action":"EMERGENCY_POWER_ON","duration_minutes":5}'
```

Catatan:
- Emergency power adalah one-time use selama proses simulator belum restart.
- Durasi default mengikuti `EMERGENCY_MINUTES`.

## Local CLI (Input Langsung dari Device)

Jika menjalankan simulator secara interaktif (`go run .`), tersedia CLI lokal:

```text
device-cli>
```

Command:
- `help`
- `status`
- `activate_offline <signature> <jwt>`
- `activate_auto <jwt>`
- `set_online`
- `set_offline`
- `enable`
- `disable`
- `emergency [minutes]`
- `heartbeat`
- `exit`

Contoh offline activation tanpa kirim token via MQTT:

```text
device-cli> activate_offline 1a2b3c4d5e6f7788 <JWT_TOKEN>
device-cli> status
device-cli> emergency 5
```

## Token Expiration Alerts

Saat token mendekati expiry, simulator kirim alert:
- `48_HOURS_WARNING` (maks 1x/12 jam)
- `36_HOURS_WARNING` (maks 1x/6 jam)
- `24_HOURS_WARNING` (maks 1x/1 jam)

Saat token expired:
- pesan: `Your token has expired. Please contact Trakindo`
- jika state masih `ON`, alert safe-wait akan dikirim
- auto-disable final dilakukan saat unit sudah `OFF`

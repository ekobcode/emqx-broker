package device

import (
	"fmt"
	"time"
)

func (d *Device) EmergencyPowerOn(duration time.Duration) {

	d.mu.Lock()
	if d.EmergencyUsed {
		d.mu.Unlock()
		fmt.Println("Emergency already used")
		return
	}
	d.EmergencyUsed = true
	d.State = StateON
	d.mu.Unlock()

	fmt.Println("Emergency Power Activated")

	go func() {
		time.Sleep(duration)

		d.mu.Lock()
		d.State = StateOFF
		d.mu.Unlock()

		fmt.Println("Emergency Power Ended")
	}()
}

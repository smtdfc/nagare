package system

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

func BatteryStatus() (*float64, *bool) {
	switch runtime.GOOS {
	case "linux":
		entries, err := os.ReadDir("/sys/class/power_supply")
		if err != nil {
			return nil, nil
		}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "BAT") {
				continue
			}
			base := filepath.Join("/sys/class/power_supply", entry.Name())
			capacityRaw, err := os.ReadFile(filepath.Join(base, "capacity"))
			if err != nil {
				continue
			}
			percent, err := strconv.ParseFloat(strings.TrimSpace(string(capacityRaw)), 64)
			if err != nil {
				continue
			}
			statusRaw, _ := os.ReadFile(filepath.Join(base, "status"))
			status := strings.TrimSpace(string(statusRaw))
			charging := status == "Charging" || status == "Full"
			return &percent, &charging
		}
	case "darwin":
		raw, err := exec.Command("pmset", "-g", "batt").Output()
		if err != nil {
			return nil, nil
		}
		out := string(raw)
		match := regexp.MustCompile(`(\d+)%`).FindStringSubmatch(out)
		if match == nil {
			return nil, nil
		}
		percent, err := strconv.ParseFloat(match[1], 64)
		if err != nil {
			return nil, nil
		}
		var charging *bool
		switch {
		case strings.Contains(out, "discharging"):
			value := false
			charging = &value
		case strings.Contains(out, "charging") || strings.Contains(out, "charged"):
			value := true
			charging = &value
		}
		return &percent, charging
	}

	return nil, nil
}

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func cpuTempRead() (float64, bool) {
	entries, err := os.ReadDir("/sys/class/hwmon")
	if err != nil {
		return 0, false
	}
	for _, e := range entries {
		base := "/sys/class/hwmon/" + e.Name()
		nameBytes, err := os.ReadFile(base + "/name")
		if err != nil || strings.TrimSpace(string(nameBytes)) != "coretemp" {
			continue
		}
		data, err := os.ReadFile(base + "/temp1_input")
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
		if err != nil {
			continue
		}
		return v / 1000.0, true
	}
	return 0, false
}

func gpuTempRead() (int, bool) {
	out, err := exec.Command("nvidia-smi", "--query-gpu=temperature.gpu", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return 0, false
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return 0, false
	}
	return v, true
}

func tempIcon(t int) string {
	switch {
	case t > 80:
		return "󱪀"
	case t > 60:
		return "󱩿"
	default:
		return "󰍛"
	}
}

func tempBlock() string {
	var parts []string

	if temp, ok := cpuTempRead(); ok {
		ti := int(temp)
		parts = append(parts, fmt.Sprintf("%s %.0f°C", tempIcon(ti), temp))
	}

	if temp, ok := gpuTempRead(); ok {
		icon := "󰢮"
		if temp > 80 {
			icon = "󱪀"
		} else if temp > 60 {
			icon = "󱩿"
		}
		parts = append(parts, fmt.Sprintf("%s %d°C", icon, temp))
	}

	if len(parts) == 0 {
		return ""
	}
	return wal(strings.Join(parts, "  "))
}

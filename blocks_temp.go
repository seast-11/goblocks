package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Known hwmon name prefixes for CPU temperature sensors
var cpuHwmonNames = []string{"k10temp", "coretemp", "cpu_thermal", "cpu"}

// Known hwmon name prefixes for GPU temperature sensors
var gpuHwmonNames = []string{"amdgpu", "nvidia", "i915", "gpu", "gpu_thermal"}

func readHwmonAny(nameCandidates []string) (float64, bool) {
	entries, err := os.ReadDir("/sys/class/hwmon")
	if err != nil {
		return 0, false
	}
	for _, e := range entries {
		base := "/sys/class/hwmon/" + e.Name()
		nameBytes, err := os.ReadFile(base + "/name")
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(nameBytes))
		matched := false
		for _, cand := range nameCandidates {
			if name == cand || strings.HasPrefix(name, cand) {
				matched = true
				break
			}
		}
		if !matched {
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

func tempColor(t int) string {
	return thresholdColor(t, 60, 80)
}

func tempBlock() string {
	var segments []string

	if temp, ok := readHwmonAny(cpuHwmonNames); ok {
		ti := int(temp)
		segments = append(segments, walFgSegment(tempColor(ti), fmt.Sprintf("cpu:%.0f°C", temp)))
	}

	if temp, ok := readHwmonAny(gpuHwmonNames); ok {
		ti := int(temp)
		segments = append(segments, walFgSegment(tempColor(ti), fmt.Sprintf("gpu:%d°C", ti)))
	}

	if len(segments) == 0 {
		return ""
	}

	// so it looks handsome in the bar and has a space on the right side as well
	segments = append(segments, "")

	return strings.Join(segments, " ")
}

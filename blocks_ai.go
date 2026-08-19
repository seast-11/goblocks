package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func gpuClockMhz() (int, bool) {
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
		if strings.TrimSpace(string(nameBytes)) != "amdgpu" {
			continue
		}
		data, err := os.ReadFile(base + "/freq1_input")
		if err != nil {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			continue
		}
		return v / 1000000, true
	}
	return 0, false
}

func gpuPowerMw() (int, bool) {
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
		if strings.TrimSpace(string(nameBytes)) != "amdgpu" {
			continue
		}
		data, err := os.ReadFile(base + "/power1_input")
		if err != nil {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			continue
		}
		return v / 1000, true
	}
	return 0, false
}

type amdSmiGPU struct {
	MemUsage *amdSmiMemUsage `json:"mem_usage"`
}

type amdSmiMemUsage struct {
	UsedVRAM  *amdSmiValue `json:"used_vram"`
	TotalVRAM *amdSmiValue `json:"total_vram"`
	UsedGTT   *amdSmiValue `json:"used_gtt"`
	TotalGTT  *amdSmiValue `json:"total_gtt"`
}

type amdSmiValue struct {
	Value int    `json:"value"`
	Unit  string `json:"unit"`
}

type amdSmiRoot struct {
	GPUs []amdSmiGPU `json:"gpu_data"`
}

func gttUsage() (usedMB, totalMB int, ok bool) {
	out, err := exec.Command("/opt/rocm/bin/amd-smi", "metric", "--json").Output()
	if err != nil {
		return 0, 0, false
	}
	var root amdSmiRoot
	if err := json.Unmarshal(out, &root); err != nil {
		return 0, 0, false
	}
	if len(root.GPUs) == 0 {
		return 0, 0, false
	}
	mu := root.GPUs[0].MemUsage
	if mu == nil || mu.UsedGTT == nil || mu.TotalGTT == nil {
		return 0, 0, false
	}
	return mu.UsedGTT.Value, mu.TotalGTT.Value, true
}

func aiColor(clk int, powerMw int, gttGB int) (clkFg, powerFg, memFg string) {
	// Clock thresholds
	clkFg = thresholdColor(clk, 1500, 2500)

	// Power thresholds
	powerFg = thresholdColor(powerMw, 50000, 100000)

	// GTT memory thresholds
	memFg = thresholdColor(gttGB, 50, 100)

	return
}

func aiBlock() string {
	clk, clkOK := gpuClockMhz()
	powerMw, powerOK := gpuPowerMw()
	usedMB, _, memOK := gttUsage()

	if !clkOK && !powerOK && !memOK {
		return wal("󰢮 ?")
	}

	var segments []string

	if clkOK {
		clkFg, _, _ := aiColor(clk, 0, 0)
		segments = append(segments, walFgSegment(clkFg, fmt.Sprintf("󰢮 %dMHz", clk)))
	}

	if memOK {
		used := float64(usedMB)
		gttGB := used / 1024
		_, _, memFg := aiColor(0, 0, int(gttGB))
		segments = append(segments, walFgSegment(memFg, fmt.Sprintf("󰗶 %.0fG", gttGB)))
	}

	if powerOK {
		_, powerFg, _ := aiColor(0, powerMw, 0)
		segments = append(segments, walFgSegment(powerFg, fmt.Sprintf(" %.0fW", float64(powerMw)/1000)))
	}

	// so it looks handsome in the bar and has a space on the right side as well
	segments = append(segments, "")

	return strings.Join(segments, " ")
}

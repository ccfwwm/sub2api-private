package service

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type OpsLiveMemory struct {
	ReadAt             time.Time `json:"read_at"`
	RawBytes           uint64    `json:"raw_bytes"`
	LimitBytes         uint64    `json:"limit_bytes"`
	WorkingSetBytes    *uint64   `json:"working_set_bytes"`
	FileBytes          *uint64   `json:"file_bytes"`
	InactiveFileBytes  *uint64   `json:"inactive_file_bytes"`
	AnonBytes          *uint64   `json:"anon_bytes"`
	HostAvailableBytes *uint64   `json:"host_available_bytes"`
	FullAvg60          *float64  `json:"psi_full_avg60"`
	OOM                *uint64   `json:"oom"`
	OOMKills           *uint64   `json:"oom_kills"`
}

func procCounter(data, key string) *uint64 {
	for _, line := range strings.Split(data, "\n") {
		parts := strings.Fields(line)
		if len(parts) < 2 || strings.TrimSuffix(parts[0], ":") != key {
			continue
		}
		n, err := strconv.ParseUint(parts[1], 10, 64)
		if err == nil {
			return &n
		}
	}
	return nil
}

func readOpsLiveMemory() *OpsLiveMemory {
	const root = "/sys/fs/cgroup/"
	raw, ok := readUintFile(root + "memory.current")
	if !ok {
		return nil
	}
	m := &OpsLiveMemory{ReadAt: time.Now().UTC(), RawBytes: raw}
	m.LimitBytes, _ = readUintFile(root + "memory.max")
	data, _ := os.ReadFile(root + "memory.stat")
	stat := string(data)
	if inactive := procCounter(stat, "inactive_file"); inactive != nil {
		m.InactiveFileBytes = inactive
		working := raw - min(raw, *inactive)
		m.WorkingSetBytes = &working
	}
	m.FileBytes, m.AnonBytes = procCounter(stat, "file"), procCounter(stat, "anon")
	data, _ = os.ReadFile(root + "memory.events")
	m.OOM, m.OOMKills = procCounter(string(data), "oom"), procCounter(string(data), "oom_kill")
	data, _ = os.ReadFile(root + "memory.pressure")
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "full ") {
			continue
		}
		for _, v := range strings.Fields(line) {
			if f, ok := strings.CutPrefix(v, "avg60="); ok {
				if n, err := strconv.ParseFloat(f, 64); err == nil {
					m.FullAvg60 = &n
				}
			}
		}
	}
	data, _ = os.ReadFile("/proc/meminfo")
	if n := procCounter(string(data), "MemAvailable"); n != nil {
		bytes := *n * 1024
		m.HostAvailableBytes = &bytes
	}
	return m
}

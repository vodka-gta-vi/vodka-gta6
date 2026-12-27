package d3d12

import "strings"

type RtxProfile struct {
	LauncherVersion string `json:"launcherVersion"`
	AgilitySDK      string `json:"agilitySdk"`
	VramGB          int    `json:"vramGb"`
	ShaderHeapMB    int    `json:"shaderHeapMb"`
	DlssPreset      string `json:"dlssPreset"`
	FrameGenEnabled bool   `json:"frameGenEnabled"`
	MinPagefileGB   int    `json:"minPagefileGb"`
}

func BuildProfile(vramGB int, dlss string) RtxProfile {
	preset := strings.ToLower(strings.TrimSpace(dlss))
	switch preset {
	case "dlaa", "quality", "balanced", "performance":
	default:
		preset = "quality"
	}

	heap := 1536
	frameGen := false
	switch {
	case vramGB >= 20:
		heap = 3072
		frameGen = true
	case vramGB >= 16:
		heap = 2304
		frameGen = true
	case vramGB >= 12:
		heap = 1792
		frameGen = true
	default:
		vramGB = 8
		heap = 1152
	}

	return RtxProfile{
		LauncherVersion: "0.5.6",
		AgilitySDK:      "1.620.2",
		VramGB:          vramGB,
		ShaderHeapMB:    heap,
		DlssPreset:      preset,
		FrameGenEnabled: frameGen,
		MinPagefileGB:   32,
	}
}

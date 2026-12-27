package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/vodka-larp/vodka-gta6/internal/d3d12"
	"github.com/vodka-larp/vodka-gta6/internal/pad"
)

type Report struct {
	Suite      string            `json:"suite"`
	Graphics   d3d12.RtxProfile  `json:"graphics"`
	Controller pad.ControllerMap `json:"controller"`
}

func main() {
	vram := flag.Int("vram", 16, "GPU VRAM in GB")
	dlss := flag.String("dlss", "quality", "DLSS preset (dlaa|quality|balanced|performance)")
	padKind := flag.String("pad", "dualsense", "Controller kind (dualsense|xinput)")
	flag.Parse()

	report := Report{
		Suite:      "vodka-gta6",
		Graphics:   d3d12.BuildProfile(*vram, *dlss),
		Controller: pad.ResolveController(*padKind),
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
		os.Exit(1)
	}
}

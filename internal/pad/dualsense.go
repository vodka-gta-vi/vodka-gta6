package pad

import "strings"

type ControllerMap struct {
	Device          string  `json:"device"`
	StickDeadzone   float64 `json:"stickDeadzone"`
	AdaptiveTrigger bool    `json:"adaptiveTrigger"`
	PollRateHz      int     `json:"pollRateHz"`
}

func ResolveController(kind string) ControllerMap {
	if strings.EqualFold(strings.TrimSpace(kind), "dualsense") {
		return ControllerMap{
			Device:          "DualSense-USB",
			StickDeadzone:   0.08,
			AdaptiveTrigger: true,
			PollRateHz:      1000,
		}
	}
	return ControllerMap{
		Device:          "XInput-Standard",
		StickDeadzone:   0.10,
		AdaptiveTrigger: false,
		PollRateHz:      500,
	}
}

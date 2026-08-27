package service

import "example.com/astro-window-planner-yq/internal/bug008"

func CalibrateObservationBatches(input bug008.Input) bug008.Result {
	return bug008.Calibrate(input)
}

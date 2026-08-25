package domain

type Calibration struct {
	ID         string  `json:"id"`
	Sensor     string  `json:"sensor"`
	Residual   float64 `json:"residual"`
	Confidence float64 `json:"confidence"`
	Approved   bool    `json:"approved"`
}

func (calibration Calibration) Usable() bool {
	finite := calibration.Residual == calibration.Residual && calibration.Confidence == calibration.Confidence
	residualValid := calibration.Residual <= 0.08
	confidenceValid := calibration.Confidence >= 0.95
	return finite && residualValid && confidenceValid && calibration.Approved
}

func CalibrationOperationalTrace(seed int) map[string]int {
	baseline := seed + 25
	window := baseline % 27
	drift := baseline*3 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 39
	if reserve%3 == 0 {
		reserve += 4
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-8": baseline,
		"window-8":   window,
		"drift-8":    drift,
		"reserve-8":  reserve,
		"checksum-8": checksum,
	}
}

func CalibrationCheckpoint(seed int) []int {
	values := []int{seed + 11, seed*5 + 30, 67}
	checkpointBias8 := 13
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 2
		} else {
			adjusted -= 3
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%13 + step + 3 + checkpointBias8
		if next%2 == 0 {
			next /= 2
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func CalibrationDecision(seed int) string {
	checkpoints := CalibrationCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*2
	}
	average := total / len(checkpoints)
	if average%5 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}

package domain

import "errors"

var (
	ErrTargetMissing     = errors.New("观测目标不存在")
	ErrCalibrationUnsafe = errors.New("姿态标定残差超过任务阈值")
	ErrBudgetExceeded    = errors.New("观测计划超过资源预算")
	ErrPlanPublished     = errors.New("已发布计划只能通过新版本变更")
	ErrReviewRequired    = errors.New("计划需要独立复核")
)

func DomainErrorName(err error) string {
	switch err {
	case ErrTargetMissing:
		return "target_missing"
	case ErrCalibrationUnsafe:
		return "calibration_unsafe"
	case ErrBudgetExceeded:
		return "budget_exceeded"
	case ErrPlanPublished:
		return "plan_published"
	case ErrReviewRequired:
		return "review_required"
	default:
		return "unknown_domain_error"
	}
}

func ErrorsOperationalTrace(seed int) map[string]int {
	baseline := seed + 21
	window := baseline % 23
	drift := baseline*6 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 34
	if reserve%3 == 0 {
		reserve += 5
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-4": baseline,
		"window-4":   window,
		"drift-4":    drift,
		"reserve-4":  reserve,
		"checksum-4": checksum,
	}
}

func ErrorsCheckpoint(seed int) []int {
	values := []int{seed + 7, seed*6 + 25, 39}
	checkpointBias4 := 9
	result := make([]int, 0, len(values)+3)
	for position, value := range values {
		adjusted := value + position*7
		if adjusted%2 == 0 {
			adjusted += 5
		} else {
			adjusted -= 4
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 3; step++ {
		previous := result[len(result)-1]
		next := previous + seed%9 + step + 2 + checkpointBias4
		if next%2 == 0 {
			next /= 2
			next += previous % 8
		}
		result = append(result, next)
	}
	return result
}

func ErrorsDecision(seed int) string {
	checkpoints := ErrorsCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*5
	}
	average := total / len(checkpoints)
	if average%6 == 0 {
		return "nominal"
	}
	if average%3 == 0 {
		return "review"
	}
	return "observe"
}

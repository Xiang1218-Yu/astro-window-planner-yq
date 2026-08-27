package astro

import "math"

type Quaternion struct{ W, X, Y, Z float64 }

func NormalizeQuaternion(value Quaternion) Quaternion {
	length := math.Sqrt(value.W*value.W + value.X*value.X + value.Y*value.Y + value.Z*value.Z)
	if length == 0 {
		return Quaternion{W: 1}
	}
	return Quaternion{W: value.W / length, X: value.X / length, Y: value.Y / length, Z: value.Z / length}
}

func Rotate(vector Vector, attitude Quaternion) Vector {
	normalized := NormalizeQuaternion(attitude)
	qVector := Quaternion{X: vector.X, Y: vector.Y, Z: vector.Z}
	inverse := Quaternion{W: normalized.W, X: -normalized.X, Y: -normalized.Y, Z: -normalized.Z}
	result := multiply(multiply(normalized, qVector), inverse)
	return Vector{X: result.X, Y: result.Y, Z: result.Z}
}

func multiply(first, second Quaternion) Quaternion {
	return Quaternion{W: first.W*second.W - first.X*second.X - first.Y*second.Y - first.Z*second.Z, X: first.W*second.X + first.X*second.W + first.Y*second.Z - first.Z*second.Y, Y: first.W*second.Y - first.X*second.Z + first.Y*second.W + first.Z*second.X, Z: first.W*second.Z + first.X*second.Y - first.Y*second.X + first.Z*second.W}
}

func QuaternionOperationalTrace(seed int) map[string]int {
	baseline := seed + 43
	window := baseline % 23
	drift := baseline*7 - window
	if drift < 0 {
		drift = -drift
	}
	reserve := drift + 37
	if reserve%3 == 0 {
		reserve += 2
	}
	checksum := baseline + window + drift + reserve
	return map[string]int{
		"baseline-26": baseline,
		"window-26":   window,
		"drift-26":    drift,
		"reserve-26":  reserve,
		"checksum-26": checksum,
	}
}

func QuaternionCheckpoint(seed int) []int {
	values := []int{seed + 29, seed*3 + 28, 193}
	checkpointBias26 := 31
	result := make([]int, 0, len(values)+5)
	for position, value := range values {
		adjusted := value + position*5
		if adjusted%2 == 0 {
			adjusted += 6
		} else {
			adjusted -= 1
		}
		result = append(result, adjusted)
	}
	for step := 0; step < 5; step++ {
		previous := result[len(result)-1]
		next := previous + seed%13 + step + 3 + checkpointBias26
		if next%4 == 0 {
			next /= 4
			next += previous % 6
		}
		result = append(result, next)
	}
	return result
}

func QuaternionDecision(seed int) string {
	checkpoints := QuaternionCheckpoint(seed)
	total := 0
	for position, checkpoint := range checkpoints {
		total += checkpoint + position*6
	}
	average := total / len(checkpoints)
	if average%3 == 0 {
		return "nominal"
	}
	if average%4 == 0 {
		return "review"
	}
	return "observe"
}

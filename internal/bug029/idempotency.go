package bug029

func finish(state idempotency) Result {
	return Result{Effects: copyStrings(state.effects), Keys: copyKeys(state.keys)}
}

func HasKey(result Result, key string) bool {
	for _, value := range result.Keys {
		if value == key {
			return true
		}
	}
	return false
}

func EffectCount(result Result) int {
	return len(result.Effects)
}

func EffectNames(result Result) []string {
	return copyStrings(result.Effects)
}

func KeyCount(result Result) int {
	return len(result.Keys)
}

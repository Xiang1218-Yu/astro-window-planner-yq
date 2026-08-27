package bug014

func fail(response response, message string) Result {
	result := copyResponse(response)
	result.Error = message
	result.Status = statusForError(response)
	if response.committed {
		result.Body = ""
	}
	return result
}

func Downstream(input Input) string {
	return input.DownstreamError
}

func HasBody(result Result) bool {
	return result.Body != ""
}

func ShouldRetry(result Result) bool {
	return result.Error != "" && !result.HeaderCommitted
}

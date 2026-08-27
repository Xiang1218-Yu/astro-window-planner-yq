package bug014

func Serve(input Input) Result {
	if !valid(input) {
		return Result{Error: "invalid response"}
	}
	response := newResponse(input)
	writeHeaders(&response)
	if input.DownstreamError != "" {
		return fail(response, input.DownstreamError)
	}
	return complete(response)
}

func writeHeaders(response *response) {
	response.committed = true
}

func complete(response response) Result {
	return copyResponse(response)
}

func statusForError(response response) int {
	if response.committed {
		return response.status
	}
	return 500
}

package bug014

type Input struct {
	Status          int
	Body            string
	DownstreamError string
}

type Result struct {
	HeaderCommitted bool
	Status          int
	Body            string
	Error           string
}

type response struct {
	committed bool
	status    int
	body      string
}

func valid(input Input) bool {
	return input.Status > 0 && input.Body != ""
}

func newResponse(input Input) response {
	return response{status: input.Status, body: input.Body}
}

func copyResponse(value response) Result {
	return Result{HeaderCommitted: value.committed, Status: value.status, Body: value.body}
}

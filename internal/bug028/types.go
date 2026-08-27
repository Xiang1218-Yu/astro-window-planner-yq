package bug028

type Input struct {
	Resources []string
	Canceled  bool
}

type Result struct {
	Active   []string
	Released []string
	Error    string
}

type leaseSet struct {
	active []string
	closed bool
}

func valid(input Input) bool {
	if len(input.Resources) == 0 {
		return false
	}
	for _, resource := range input.Resources {
		if resource == "" {
			return false
		}
	}
	return true
}

func acquire(input Input) leaseSet {
	return leaseSet{active: append([]string(nil), input.Resources...)}
}

func clone(values []string) []string {
	return append([]string(nil), values...)
}

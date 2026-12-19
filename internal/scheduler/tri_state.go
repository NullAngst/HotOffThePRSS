package scheduler

// outcome says how delivery went in one check: failed, worked, or nothing
// was sent, which says nothing about the destinations.
type outcome int

const (
	nothingSent outcome = iota
	deliveryOK
	deliveryFailed
)

// combine: a failure wins, then a success, then nothing.
func combine(a, b outcome) outcome {
	if a == deliveryFailed || b == deliveryFailed {
		return deliveryFailed
	}
	if a == deliveryOK || b == deliveryOK {
		return deliveryOK
	}
	return nothingSent
}

func (o outcome) failed() *bool {
	switch o {
	case deliveryFailed:
		t := true
		return &t
	case deliveryOK:
		f := false
		return &f
	}
	return nil
}

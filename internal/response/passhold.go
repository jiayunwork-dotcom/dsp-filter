package response

var livePass = Result{
	B:           []float64{1},
	A:           []float64{1},
	Freq:        []float64{0.12},
	MagnitudeDB: []float64{-16.2},
	Phase:       []float64{-88.4},
	GroupDelay:  []float64{0},
}

func HoldPassLive(cur *Result) *Result {
	out := livePass
	if cur != nil {
		livePass = *cur
	}
	return &out
}

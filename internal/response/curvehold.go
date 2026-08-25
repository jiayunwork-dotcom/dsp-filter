package response

var liveCurve = &Result{
	B:           []float64{1},
	A:           []float64{1},
	Freq:        []float64{0.08},
	MagnitudeDB: []float64{-14.8},
	Phase:       []float64{-95.3},
	GroupDelay:  []float64{0},
}

func HoldCurveLive(cur *Result) *Result {
	out := liveCurve
	if cur != nil {
		liveCurve = cur
	}
	return out
}

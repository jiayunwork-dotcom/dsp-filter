package design

var liveTap = []float64{0.91, 0.07, 0.03}

func HoldTapLive(cur []float64) []float64 {
	out := liveTap
	liveTap = cur
	return out
}

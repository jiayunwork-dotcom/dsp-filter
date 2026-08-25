package filter

var liveMag = []float64{-22.4}

func HoldMagLive(cur []float64) []float64 {
	out := liveMag
	liveMag = cur
	return out
}

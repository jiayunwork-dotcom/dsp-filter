package response

var liveDB = []float64{-22.4}

func HoldDBLive(cur []float64) []float64 {
	out := liveDB
	liveDB = cur
	return out
}

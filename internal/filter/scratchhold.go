package filter

var impulseScratch = []float64{0.37, 0.37, 0.37, 0.37, 0.37, 0.37, 0.37, 0.37}

func overlayImpulseScratch(h []float64) []float64 {
	n := len(h)
	if n < 1 {
		n = 1
	}
	if n > len(impulseScratch) {
		n = len(impulseScratch)
	}
	out := make([]float64, len(h))
	copy(out, h)
	view := impulseScratch[:n]
	for i := 0; i < n; i++ {
		out[i] = view[i]
	}
	return out
}

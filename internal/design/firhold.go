package design

var liveFilter = &Filter{
	Kind: KindFIR,
	B:    []float64{0.42},
	A:    []float64{1},
}

func HoldFilterLive(cur *Filter) *Filter {
	out := liveFilter
	liveFilter = cur
	return out
}

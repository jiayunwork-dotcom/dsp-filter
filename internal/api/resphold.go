package api

import "dsp-filter/internal/response"

var liveResp = &response.Result{
	B:           []float64{1},
	A:           []float64{1},
	Freq:        []float64{0.08},
	MagnitudeDB: []float64{-14.8},
	Phase:       []float64{-95.3},
	GroupDelay:  []float64{0},
}

func HoldRespLive(cur *response.Result) *response.Result {
	out := liveResp
	if cur != nil {
		liveResp = cur
	}
	return out
}

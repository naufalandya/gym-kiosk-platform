// Package matching provides the software side of fingerprint match-score
// evaluation: threshold bands and false-accept / false-reject analysis.
//
// It is deliberately independent of any vendor SDK or hardware. A real 1:N
// matcher produces a similarity score per candidate; this package decides what
// that score means (accept / manual review / reject) and lets us tune and test
// the operating threshold on score distributions — synthetic today, real vendor
// data once a scanner is chosen. Scores are normalized to 0..100 where a higher
// score means a closer match.
package matching

import (
	"math"
	"math/rand"
	"sort"
)

// Band is the operational decision derived from a match score.
type Band string

const (
	BandReject Band = "REJECT" // below review threshold: no match
	BandReview Band = "REVIEW" // borderline: needs manual/fallback verification
	BandAccept Band = "ACCEPT" // confident match
)

// Policy defines the score cut-offs. ReviewThreshold must not exceed
// AcceptThreshold; a score >= AcceptThreshold accepts, >= ReviewThreshold routes
// to manual review, otherwise rejects.
type Policy struct {
	AcceptThreshold float64 `json:"acceptThreshold"`
	ReviewThreshold float64 `json:"reviewThreshold"`
}

// Classify maps a score to a Band.
func (p Policy) Classify(score float64) Band {
	switch {
	case score >= p.AcceptThreshold:
		return BandAccept
	case score >= p.ReviewThreshold:
		return BandReview
	default:
		return BandReject
	}
}

// Valid reports whether the thresholds are ordered and within range.
func (p Policy) Valid() bool {
	return p.ReviewThreshold >= 0 && p.ReviewThreshold <= p.AcceptThreshold && p.AcceptThreshold <= 100
}

// Rates holds the error rates evaluated at a single accept threshold.
//   - FAR (false accept rate): impostor comparisons scoring at/above threshold.
//   - FRR (false reject rate): genuine comparisons scoring below threshold.
type Rates struct {
	Threshold float64 `json:"threshold"`
	FAR       float64 `json:"far"`
	FRR       float64 `json:"frr"`
}

// RatesAt computes FAR/FRR at a threshold. A comparison is accepted when its
// score is >= threshold.
func RatesAt(genuine, impostor []float64, threshold float64) Rates {
	return Rates{
		Threshold: threshold,
		FAR:       fractionAtOrAbove(impostor, threshold),
		FRR:       fractionBelow(genuine, threshold),
	}
}

// Sweep evaluates FAR/FRR across [min, max] inclusive in steps of step.
func Sweep(genuine, impostor []float64, min, max, step float64) []Rates {
	if step <= 0 {
		step = 1
	}
	out := make([]Rates, 0, int((max-min)/step)+1)
	for t := min; t <= max+1e-9; t += step {
		out = append(out, RatesAt(genuine, impostor, round2(t)))
	}
	return out
}

// EER returns the point on the sweep where FAR and FRR are closest (the equal
// error rate). rates should come from Sweep.
func EER(rates []Rates) Rates {
	best := Rates{}
	bestGap := math.Inf(1)
	for _, r := range rates {
		if gap := math.Abs(r.FAR - r.FRR); gap < bestGap {
			bestGap, best = gap, r
		}
	}
	return best
}

// ThresholdForFAR returns the lowest threshold whose FAR is at or below the
// target (which minimizes FRR while meeting the security bound). Because FAR is
// monotonically non-increasing in the threshold, the first qualifying point in
// an ascending sweep is optimal. The bool is false when no threshold reaches the
// target.
func ThresholdForFAR(rates []Rates, targetFAR float64) (Rates, bool) {
	ordered := append([]Rates(nil), rates...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Threshold < ordered[j].Threshold })
	for _, r := range ordered {
		if r.FAR <= targetFAR {
			return r, true
		}
	}
	return Rates{}, false
}

// RecommendPolicy derives an operating Policy: the accept threshold meets the
// target FAR (falling back to the EER threshold if unreachable), and the review
// band opens reviewMargin points below it.
func RecommendPolicy(genuine, impostor []float64, targetFAR, reviewMargin float64) Policy {
	rates := Sweep(genuine, impostor, 0, 100, 1)
	accept := EER(rates).Threshold
	if point, ok := ThresholdForFAR(rates, targetFAR); ok {
		accept = point.Threshold
	}
	review := accept - reviewMargin
	if review < 0 {
		review = 0
	}
	return Policy{AcceptThreshold: round2(accept), ReviewThreshold: round2(review)}
}

// SimulateScores draws n clamped-normal scores in [0,100]. It models one arm of
// a comparison population (genuine or impostor) for tuning and tests. Passing a
// seeded *rand.Rand keeps results reproducible.
func SimulateScores(rng *rand.Rand, n int, mean, sd float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = clamp(mean+rng.NormFloat64()*sd, 0, 100)
	}
	return out
}

func fractionBelow(scores []float64, t float64) float64 {
	if len(scores) == 0 {
		return 0
	}
	count := 0
	for _, s := range scores {
		if s < t {
			count++
		}
	}
	return float64(count) / float64(len(scores))
}

func fractionAtOrAbove(scores []float64, t float64) float64 {
	if len(scores) == 0 {
		return 0
	}
	return 1 - fractionBelow(scores, t)
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func round2(v float64) float64 { return math.Round(v*100) / 100 }

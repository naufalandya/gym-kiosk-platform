package matching

import (
	"math"
	"math/rand"
	"testing"
)

func TestClassifyBands(t *testing.T) {
	p := Policy{AcceptThreshold: 80, ReviewThreshold: 60}
	cases := map[float64]Band{95: BandAccept, 80: BandAccept, 70: BandReview, 60: BandReview, 59.9: BandReject, 0: BandReject}
	for score, want := range cases {
		if got := p.Classify(score); got != want {
			t.Errorf("Classify(%.1f)=%s want %s", score, got, want)
		}
	}
}

func TestRatesAt(t *testing.T) {
	genuine := []float64{70, 80, 90, 100}  // one below 75 -> FRR 0.25
	impostor := []float64{10, 20, 76, 30}  // one at/above 75 -> FAR 0.25
	r := RatesAt(genuine, impostor, 75)
	if math.Abs(r.FRR-0.25) > 1e-9 || math.Abs(r.FAR-0.25) > 1e-9 {
		t.Fatalf("unexpected rates: %+v", r)
	}
}

func TestFARIsMonotonicNonIncreasing(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	genuine := SimulateScores(rng, 2000, 82, 8)
	impostor := SimulateScores(rng, 2000, 28, 10)
	rates := Sweep(genuine, impostor, 0, 100, 1)
	for i := 1; i < len(rates); i++ {
		if rates[i].FAR > rates[i-1].FAR+1e-9 {
			t.Fatalf("FAR should not increase with threshold: t=%.0f far=%.4f > prev %.4f", rates[i].Threshold, rates[i].FAR, rates[i-1].FAR)
		}
		if rates[i].FRR < rates[i-1].FRR-1e-9 {
			t.Fatalf("FRR should not decrease with threshold: t=%.0f frr=%.4f < prev %.4f", rates[i].Threshold, rates[i].FRR, rates[i-1].FRR)
		}
	}
}

func TestSeparableDistributionsGiveLowEER(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	genuine := SimulateScores(rng, 5000, 85, 6)
	impostor := SimulateScores(rng, 5000, 25, 8)
	eer := EER(Sweep(genuine, impostor, 0, 100, 1))
	if eer.FAR > 0.02 || eer.FRR > 0.02 {
		t.Fatalf("well-separated data should yield low EER, got %+v", eer)
	}
}

func TestThresholdForFARMeetsBound(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	genuine := SimulateScores(rng, 5000, 82, 7)
	impostor := SimulateScores(rng, 5000, 30, 9)
	rates := Sweep(genuine, impostor, 0, 100, 1)
	point, ok := ThresholdForFAR(rates, 0.001)
	if !ok {
		t.Fatal("expected a threshold meeting FAR <= 0.001")
	}
	if point.FAR > 0.001 {
		t.Fatalf("threshold %.0f has FAR %.4f above target", point.Threshold, point.FAR)
	}
	// It should be the lowest such threshold: one step lower must exceed the target.
	lower := RatesAt(genuine, impostor, point.Threshold-1)
	if lower.FAR <= 0.001 {
		t.Fatalf("threshold %.0f is not the lowest meeting the bound", point.Threshold)
	}
}

func TestRecommendPolicyIsOrdered(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	genuine := SimulateScores(rng, 4000, 80, 8)
	impostor := SimulateScores(rng, 4000, 30, 10)
	p := RecommendPolicy(genuine, impostor, 0.001, 10)
	if !p.Valid() {
		t.Fatalf("recommended policy invalid: %+v", p)
	}
	if p.AcceptThreshold-p.ReviewThreshold != 10 && p.ReviewThreshold != 0 {
		t.Fatalf("review margin unexpected: %+v", p)
	}
}

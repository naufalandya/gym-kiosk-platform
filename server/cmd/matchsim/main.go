// Command matchsim tunes and reports a fingerprint match threshold on simulated
// score distributions. It is a stand-in until a vendor 1:N matcher is chosen:
// feed the real genuine/impostor score samples (or wire the same functions in
// internal/matching to live data) and the FAR/FRR/EER analysis is identical.
//
// Example:
//
//	go run ./cmd/matchsim -genuine-mean 82 -impostor-mean 28 -target-far 0.001
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"text/tabwriter"

	"gymops/server/internal/matching"
)

func main() {
	genuineMean := flag.Float64("genuine-mean", 82, "mean match score of genuine comparisons")
	genuineSD := flag.Float64("genuine-sd", 8, "std dev of genuine comparisons")
	impostorMean := flag.Float64("impostor-mean", 28, "mean match score of impostor comparisons")
	impostorSD := flag.Float64("impostor-sd", 10, "std dev of impostor comparisons")
	n := flag.Int("n", 5000, "samples per population")
	seed := flag.Int64("seed", 1, "RNG seed for reproducibility")
	targetFAR := flag.Float64("target-far", 0.001, "maximum acceptable false accept rate")
	reviewMargin := flag.Float64("review-margin", 10, "points below accept threshold that open manual review")
	flag.Parse()

	rng := rand.New(rand.NewSource(*seed))
	genuine := matching.SimulateScores(rng, *n, *genuineMean, *genuineSD)
	impostor := matching.SimulateScores(rng, *n, *impostorMean, *impostorSD)

	rates := matching.Sweep(genuine, impostor, 0, 100, 5)
	fmt.Printf("GymOps match threshold simulation (n=%d/pop, seed=%d)\n", *n, *seed)
	fmt.Printf("genuine ~ N(%.0f, %.0f)   impostor ~ N(%.0f, %.0f)\n\n", *genuineMean, *genuineSD, *impostorMean, *impostorSD)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "threshold\tFAR%\tFRR%")
	for _, r := range rates {
		fmt.Fprintf(w, "%.0f\t%.3f\t%.3f\n", r.Threshold, r.FAR*100, r.FRR*100)
	}
	w.Flush()

	eer := matching.EER(matching.Sweep(genuine, impostor, 0, 100, 1))
	fmt.Printf("\nEER: threshold %.0f  (FAR %.3f%%, FRR %.3f%%)\n", eer.Threshold, eer.FAR*100, eer.FRR*100)

	policy := matching.RecommendPolicy(genuine, impostor, *targetFAR, *reviewMargin)
	fmt.Printf("Recommended policy for FAR <= %.3f%%:\n", *targetFAR*100)
	fmt.Printf("  ACCEPT score >= %.0f\n", policy.AcceptThreshold)
	fmt.Printf("  REVIEW score >= %.0f (and < %.0f)\n", policy.ReviewThreshold, policy.AcceptThreshold)
	fmt.Printf("  REJECT score <  %.0f\n", policy.ReviewThreshold)
}

package sim

import "testing"

func TestSeeds(t *testing.T) {
	for seed := uint64(1); seed <= 200; seed++ {
		if err := Run(seed); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
}

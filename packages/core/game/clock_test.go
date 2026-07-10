package game

import "testing"

func TestTimeBasedActionsUseStateClock(t *testing.T) {
	withTempHome(t)
	SeedRNG(7)

	s := NewState("clock-test")
	s.BTC = 1_000_000
	s.LastTickUnix = simTestBaseUnix

	if err := s.BuyGPU("gtx1060"); err != nil {
		t.Fatalf("BuyGPU: %v", err)
	}
	shipped := s.GPUs[len(s.GPUs)-1]
	if shipped.ShipsAt < simTestBaseUnix+30 || shipped.ShipsAt > simTestBaseUnix+179 {
		t.Fatalf("ShipsAt = %d, want state clock + 30..179 seconds", shipped.ShipsAt)
	}
}

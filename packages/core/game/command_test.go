package game

import "testing"

func TestApplyCommandUsesSamePurchasePath(t *testing.T) {
	withTempHome(t)
	s := NewState("command-test")
	s.BTC = 1_000
	s.LastTickUnix = simTestBaseUnix

	beforeBTC := s.BTC
	beforeGPUs := len(s.GPUs)
	if err := s.ApplyCommand(Command{Action: "buy_gpu", ID: "gtx1060"}); err != nil {
		t.Fatalf("ApplyCommand: %v", err)
	}
	if len(s.GPUs) != beforeGPUs+1 {
		t.Fatalf("GPU count = %d, want %d", len(s.GPUs), beforeGPUs+1)
	}
	if s.BTC >= beforeBTC {
		t.Fatalf("BTC = %.2f, purchase did not charge state", s.BTC)
	}
	if got := s.GPUs[len(s.GPUs)-1].ShipsAt; got < simTestBaseUnix+30 || got > simTestBaseUnix+179 {
		t.Fatalf("ShipsAt = %d, command escaped virtual clock", got)
	}
}

func TestApplyCommandRejectsUnknownAction(t *testing.T) {
	withTempHome(t)
	s := NewState("command-test")
	if err := s.ApplyCommand(Command{Action: "not_real"}); err == nil {
		t.Fatal("unknown command unexpectedly succeeded")
	}
}

func TestLegacyPerkCommandRefreshesCurrentState(t *testing.T) {
	withTempHome(t)
	legacy := &LegacyStore{TotalLP: 500}
	if err := legacy.Save(); err != nil {
		t.Fatalf("save legacy: %v", err)
	}
	s := NewState("legacy-command")

	if err := s.ApplyCommand(Command{Action: "buy_legacy_perk", ID: "efficiency_5pct"}); err != nil {
		t.Fatalf("ApplyCommand: %v", err)
	}
	if got := s.EfficiencyMult(); got != 1.05 {
		t.Fatalf("efficiency = %.2f, want refreshed 1.05", got)
	}
}

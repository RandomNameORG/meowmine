package game

import (
	"testing"
	"time"
)

// The order queue is the office-idle mechanism that lets one check-in
// schedule the next block of progress (idle-safety rule 6). These tests pin
// the three behaviors that make it safe: strict FIFO with wait-not-skip,
// drop-not-deadlock for vanished targets, and drain inside a single offline
// catch-up Tick.

func newQueueTestState(t *testing.T) *State {
	t.Helper()
	withTempHome(t)
	s := NewState("queue-test")
	now := time.Now().Unix()
	s.LastTickUnix = now
	s.LastBillUnix = now
	s.LastWagesUnix = now
	return s
}

func TestQueueAddValidation(t *testing.T) {
	s := newQueueTestState(t)
	if err := s.QueueAdd(Command{Action: "upgrade_gpu", InstanceID: 1}); err == nil {
		t.Error("upgrade_gpu (brick risk) must not be queueable")
	}
	if err := s.QueueAdd(Command{Action: "buy_gpu", ID: "nope"}); err == nil {
		t.Error("unknown GPU id must be rejected at queue time")
	}
	if err := s.QueueAdd(Command{Action: "unlock_room", ID: "alley"}); err == nil {
		t.Error("already-unlocked room must be rejected at queue time")
	}
	for i := 0; i < MaxQueueLen; i++ {
		if err := s.QueueAdd(Command{Action: "buy_gpu", ID: "gtx1060"}); err != nil {
			t.Fatalf("add %d: %v", i, err)
		}
	}
	if err := s.QueueAdd(Command{Action: "buy_gpu", ID: "gtx1060"}); err == nil {
		t.Errorf("queue must cap at %d orders", MaxQueueLen)
	}
}

func TestQueueBuyWaitsUntilAffordableThenExecutes(t *testing.T) {
	s := newQueueTestState(t)
	s.BTC = 10 // can't afford a gtx1060ti (320)
	if err := s.QueueAdd(Command{Action: "buy_gpu", ID: "gtx1060ti"}); err != nil {
		t.Fatal(err)
	}
	gpusBefore := len(s.GPUs)
	s.Tick(s.LastTickUnix + 1)
	if len(s.Queue) != 1 || len(s.GPUs) != gpusBefore {
		t.Fatal("unaffordable order should wait, not execute or drop")
	}
	s.BTC = 1000
	s.Tick(s.LastTickUnix + 1)
	if len(s.Queue) != 0 {
		t.Fatal("order should execute once affordable")
	}
	if len(s.GPUs) != gpusBefore+1 {
		t.Fatal("executed buy order should add a shipping GPU")
	}
}

func TestQueueStrictFIFOHeadBlocks(t *testing.T) {
	s := newQueueTestState(t)
	s.BTC = 200 // enough for the second order (120), not the head (320)
	if err := s.QueueAdd(Command{Action: "buy_gpu", ID: "gtx1060ti"}); err != nil {
		t.Fatal(err)
	}
	if err := s.QueueAdd(Command{Action: "buy_gpu", ID: "gtx1060"}); err != nil {
		t.Fatal(err)
	}
	s.Tick(s.LastTickUnix + 1)
	if len(s.Queue) != 2 {
		t.Fatal("a waiting head must block later orders (strict FIFO), so a queued plan executes in the order it was scheduled")
	}
}

func TestQueuePreQueuedRepairWaitsForBreakage(t *testing.T) {
	s := newQueueTestState(t)
	var rig *GPU
	for _, g := range s.GPUs {
		if g.Status == "running" {
			rig = g
			break
		}
	}
	if rig == nil {
		t.Fatal("no running starter GPU")
	}
	s.BTC = 100000
	if err := s.QueueAdd(Command{Action: "repair_gpu", InstanceID: rig.InstanceID}); err != nil {
		t.Fatal(err)
	}
	s.Tick(s.LastTickUnix + 1)
	if len(s.Queue) != 1 {
		t.Fatal("repair order for a healthy GPU should wait")
	}
	rig.Status = "broken"
	rig.HoursLeft = 0
	s.Tick(s.LastTickUnix + 1)
	if len(s.Queue) != 0 {
		t.Fatal("repair order should fire once the GPU breaks")
	}
	if rig.Status != "running" || rig.HoursLeft <= 0 {
		t.Fatalf("GPU should be repaired, got status=%q hours=%v", rig.Status, rig.HoursLeft)
	}
}

func TestQueueDropsOrderForVanishedGPU(t *testing.T) {
	s := newQueueTestState(t)
	var rig *GPU
	for _, g := range s.GPUs {
		if g.Status == "running" {
			rig = g
			break
		}
	}
	if err := s.QueueAdd(Command{Action: "repair_gpu", InstanceID: rig.InstanceID}); err != nil {
		t.Fatal(err)
	}
	if err := s.SellGPU(rig.InstanceID); err != nil {
		t.Fatal(err)
	}
	s.Tick(s.LastTickUnix + 1)
	if len(s.Queue) != 0 {
		t.Fatal("order for a scrapped GPU must drop, not deadlock the queue")
	}
}

func TestQueueDrainsInsideOneOfflineCatchup(t *testing.T) {
	s := newQueueTestState(t)
	s.BTC = 5000
	// Two buys + a room unlock: a scheduled work block.
	for _, cmd := range []Command{
		{Action: "buy_gpu", ID: "gtx1060"},
		{Action: "buy_gpu", ID: "gtx1060"},
		{Action: "unlock_room", ID: "university"},
	} {
		if err := s.QueueAdd(cmd); err != nil {
			t.Fatal(err)
		}
	}
	gpusBefore := len(s.GPUs)
	// One catch-up Tick spanning 2h, as RunOfflineCatchup issues.
	s.Tick(s.LastTickUnix + 2*3600)
	if len(s.Queue) != 0 {
		t.Fatalf("affordable block should fully drain in one catch-up tick, %d left", len(s.Queue))
	}
	if len(s.GPUs) != gpusBefore+2 {
		t.Fatal("both queued buys should have executed")
	}
	if _, ok := s.Rooms["university"]; !ok {
		t.Fatal("queued room unlock should have executed")
	}
}

func TestQueueCommandsViaSharedContract(t *testing.T) {
	s := newQueueTestState(t)
	err := s.ApplyCommand(Command{Action: "queue_add", Queued: &Command{Action: "buy_gpu", ID: "gtx1060"}})
	if err != nil {
		t.Fatal(err)
	}
	err = s.ApplyCommand(Command{Action: "queue_add", Queued: &Command{Action: "buy_gpu", ID: "gtx1060ti"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyCommand(Command{Action: "queue_remove", Amount: 0}); err != nil {
		t.Fatal(err)
	}
	if len(s.Queue) != 1 || s.Queue[0].ID != "gtx1060ti" {
		t.Fatalf("queue_remove should drop by index, queue=%v", s.Queue)
	}
	if err := s.ApplyCommand(Command{Action: "queue_clear"}); err != nil {
		t.Fatal(err)
	}
	if len(s.Queue) != 0 {
		t.Fatal("queue_clear should empty the queue")
	}
}

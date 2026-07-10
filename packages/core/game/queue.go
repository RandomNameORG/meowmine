package game

import (
	"fmt"

	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/data"
	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/i18n"
)

// The order queue lets a low-attention player schedule the next block of
// progress at one check-in (idle-safety rule 6 in
// docs/research/office-idle-single-engine.md): queued orders execute in FIFO
// order during Tick as soon as they become affordable. Only risk-free
// spend-BTC actions are queueable — GPU upgrades (brick chance) stay manual
// so unattended play never eats a surprise loss.

// MaxQueueLen caps how much progress one check-in can schedule. The cap is
// the balance knob that keeps the queue "plan the next work block" rather
// than "program the whole run"; retune it with the frequency matrix.
const MaxQueueLen = 8

// queueableActions is the allowlist for QueueAdd.
var queueableActions = map[string]bool{
	"buy_gpu":     true,
	"repair_gpu":  true,
	"unlock_room": true,
}

// QueueAdd validates and appends one order to the queue.
func (s *State) QueueAdd(cmd Command) error {
	if !queueableActions[cmd.Action] {
		return fmt.Errorf("action %q cannot be queued", cmd.Action)
	}
	if len(s.Queue) >= MaxQueueLen {
		return fmt.Errorf("queue is full (%d orders max)", MaxQueueLen)
	}
	// Reject orders that can never become valid, so the queue can't be
	// seeded with a permanent head-of-line blocker.
	switch cmd.Action {
	case "buy_gpu":
		if _, ok := data.GPUByID(cmd.ID); !ok {
			return fmt.Errorf("no such GPU: %s", cmd.ID)
		}
	case "repair_gpu":
		if s.gpuByInstance(cmd.InstanceID) == nil {
			return fmt.Errorf("no such GPU instance")
		}
	case "unlock_room":
		if _, ok := data.RoomByID(cmd.ID); !ok {
			return fmt.Errorf("no such room: %s", cmd.ID)
		}
		if _, unlocked := s.Rooms[cmd.ID]; unlocked {
			return fmt.Errorf("already unlocked")
		}
	}
	s.Queue = append(s.Queue, cmd)
	s.appendLog("info", i18n.T("log.queue.added", s.QueueOrderLabel(cmd)))
	return nil
}

// QueueRemove drops the order at the given index.
func (s *State) QueueRemove(idx int) error {
	if idx < 0 || idx >= len(s.Queue) {
		return fmt.Errorf("no queued order #%d", idx)
	}
	s.Queue = append(s.Queue[:idx], s.Queue[idx+1:]...)
	return nil
}

// QueueClear empties the queue.
func (s *State) QueueClear() {
	s.Queue = nil
}

// advanceQueue drains the head of the order queue every tick. Orders wait
// (not-yet-affordable, no free slot, GPU not broken yet) or drop (target
// vanished). Draining loops so a single offline catch-up Tick can execute a
// whole scheduled block; affordability is still checked per order, and any
// order that waits stops the drain to preserve FIFO semantics.
func (s *State) advanceQueue(now int64) {
	for len(s.Queue) > 0 {
		cmd := s.Queue[0]
		ready, drop := s.queueOrderReady(cmd)
		if drop {
			s.Queue = s.Queue[1:]
			s.appendLog("info", i18n.T("log.queue.dropped", s.QueueOrderLabel(cmd)))
			continue
		}
		if !ready {
			return
		}
		s.Queue = s.Queue[1:]
		if err := s.ApplyCommand(cmd); err != nil {
			// Readiness raced with the action's own validation; treat as a
			// drop rather than re-queueing a possibly-poisoned order.
			s.appendLog("info", i18n.T("log.queue.dropped", s.QueueOrderLabel(cmd)))
		}
	}
}

// queueOrderReady reports whether the order can execute now (ready) or can
// never execute (drop). (false, false) means "keep waiting".
func (s *State) queueOrderReady(cmd Command) (ready, drop bool) {
	switch cmd.Action {
	case "buy_gpu":
		def, ok := data.GPUByID(cmd.ID)
		if !ok {
			return false, true
		}
		return s.BTC >= float64(def.Price) && s.RoomHasFreeSlot(s.CurrentRoom), false
	case "repair_gpu":
		g := s.gpuByInstance(cmd.InstanceID)
		if g == nil {
			return false, true
		}
		if g.Status != "broken" && !s.GPUWornOut(g) {
			// Not repairable yet — a pre-queued repair waits for the break.
			return false, false
		}
		return s.BTC >= float64(s.repairCost(g)), false
	case "unlock_room":
		def, ok := data.RoomByID(cmd.ID)
		if !ok {
			return false, true
		}
		if _, unlocked := s.Rooms[cmd.ID]; unlocked {
			return false, true
		}
		return s.BTC >= float64(def.UnlockCost), false
	}
	return false, true // unknown action in a hand-edited save: drop
}

// QueueOrderLabel renders a short human label for queue log lines.
func (s *State) QueueOrderLabel(cmd Command) string {
	switch cmd.Action {
	case "buy_gpu":
		if def, ok := data.GPUByID(cmd.ID); ok {
			return i18n.T("queue.label.buy", def.LocalName())
		}
		return i18n.T("queue.label.buy", cmd.ID)
	case "repair_gpu":
		if g := s.gpuByInstance(cmd.InstanceID); g != nil {
			if def, ok := data.GPUByID(g.DefID); ok {
				return i18n.T("queue.label.repair", def.LocalName())
			}
		}
		return i18n.T("queue.label.repair", fmt.Sprintf("#%d", cmd.InstanceID))
	case "unlock_room":
		if def, ok := data.RoomByID(cmd.ID); ok {
			return i18n.T("queue.label.unlock", def.LocalName())
		}
		return i18n.T("queue.label.unlock", cmd.ID)
	}
	return cmd.Action
}

// gpuByInstance returns the owned GPU with the given instance id, or nil.
func (s *State) gpuByInstance(instanceID int) *GPU {
	for _, g := range s.GPUs {
		if g.InstanceID == instanceID {
			return g
		}
	}
	return nil
}

// repairCost returns the BTC cost to repair g: 30% of purchase price with
// the PCB Surgery discount applied. Shared by RepairGPU, RepairAllBroken,
// and the queue's affordability check so the three can't drift.
func (s *State) repairCost(g *GPU) int {
	price := 3000 // MEOWCore default
	if def, ok := data.GPUByID(g.DefID); ok {
		price = def.Price
	}
	return int(float64(price*3/10) * s.RepairCostMult())
}

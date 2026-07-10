package game

import "fmt"

// Command is the shared player-action contract used by every host. Keeping
// routing here means Web, terminal, and curve simulations cannot drift into
// subtly different action semantics.
type Command struct {
	Action      string   `json:"action"`
	ID          string   `json:"id,omitempty"`
	Dim         string   `json:"dim,omitempty"`
	InstanceID  int      `json:"instance_id,omitempty"`
	Tier        int      `json:"tier,omitempty"`
	Amount      int      `json:"amount,omitempty"`
	Boosts      []string `json:"boosts,omitempty"`
	BlueprintID string   `json:"blueprint_id,omitempty"`
	// Queued is the payload for the "queue_add" action: the order to place
	// in the state's order queue (see queue.go).
	Queued *Command `json:"queued,omitempty"`
}

// ApplyCommand validates and applies one player action to the state. Session
// lifecycle operations such as reset and retire stay in the host because they
// replace the State rather than mutate the current run.
func (s *State) ApplyCommand(cmd Command) error {
	switch cmd.Action {
	case "buy_gpu":
		return s.BuyGPU(cmd.ID)
	case "switch_room":
		return s.SwitchRoom(cmd.ID)
	case "unlock_room":
		return s.UnlockRoom(cmd.ID)
	case "upgrade_defense":
		return s.UpgradeDefense(cmd.Dim)
	case "upgrade_gpu":
		return s.UpgradeGPU(cmd.InstanceID)
	case "repair_gpu":
		return s.RepairGPU(cmd.InstanceID)
	case "scrap_gpu":
		return s.SellGPU(cmd.InstanceID)
	case "cycle_oc":
		return s.CycleGPUOC(cmd.InstanceID)
	case "vent":
		return s.EmergencyVent()
	case "toggle_pause":
		s.TogglePause()
		return nil
	case "unlock_skill":
		return s.UnlockSkill(cmd.ID)
	case "hire_merc":
		return s.HireMerc(cmd.ID)
	case "bribe_merc":
		return s.BribeMerc(cmd.InstanceID)
	case "fire_merc":
		return s.FireMerc(cmd.InstanceID)
	case "pump_dump":
		return s.TriggerPumpDump()
	case "start_research":
		return s.StartResearch(cmd.Tier, cmd.Boosts)
	case "print_meowcore":
		return s.PrintMEOWCore(cmd.BlueprintID)
	case "level_mastery":
		_, err := s.LevelUpMastery(cmd.ID)
		return err
	case "join_syndicate":
		return s.JoinSyndicate(s.NowUnix())
	case "leave_syndicate":
		return s.LeaveSyndicate()
	case "buy_legacy_perk":
		return s.BuyLegacyPerk(cmd.ID)
	case "queue_add":
		if cmd.Queued == nil {
			return fmt.Errorf("queue_add needs a queued order")
		}
		return s.QueueAdd(*cmd.Queued)
	case "queue_remove":
		return s.QueueRemove(cmd.Amount)
	case "queue_clear":
		s.QueueClear()
		return nil
	default:
		return fmt.Errorf("unknown action %q", cmd.Action)
	}
}

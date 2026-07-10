package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/data"
	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/game"
	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/i18n"
)

var defenseDims = []struct {
	Key   string
	Dim   string
	I18n  string
}{
	{"l", "lock", "rooms.dim.lock"},
	{"c", "cctv", "rooms.dim.cctv"},
	{"w", "wiring", "rooms.dim.wiring"},
	{"o", "cooling", "rooms.dim.cooling"},
	{"a", "armor", "rooms.dim.armor"},
}

func (a App) renderRoomsView() string {
	rooms := data.Rooms()
	lines := []string{TitleStyle.Render(i18n.T("rooms.title"))}
	lines = append(lines, DimStyle.Render(i18n.T("rooms.help")))
	lines = append(lines, "")

	for i, r := range rooms {
		marker := "  "
		if i == a.roomsCursor {
			marker = TitleStyle.Render("▶ ")
		}
		unlocked := a.state.Rooms[r.ID] != nil
		current := r.ID == a.state.CurrentRoom
		state := ""
		switch {
		case current:
			state = BTCStyle.Render(i18n.T("rooms.here"))
		case unlocked:
			state = DimStyle.Render(i18n.T("rooms.unlocked"))
		default:
			state = BTCStyle.Render(i18n.T("rooms.to_unlock", game.FmtBTCInt(r.UnlockCost)))
		}
		lines = append(lines, fmt.Sprintf("%s%-32s  %-10s  slots %-2d  rent %s/h",
			marker, r.LocalName(), state, r.Slots, game.FmtBTCInt(r.RentPerHour),
		))
	}

	lines = append(lines, "")
	if a.roomsCursor < len(rooms) {
		sel := rooms[a.roomsCursor]
		lines = append(lines, lipgloss.NewStyle().Foreground(AccentPurple).Italic(true).Render("  "+sel.LocalFlavor()))
		lines = append(lines, DimStyle.Render(i18n.T("rooms.stats", sel.BaseCooling, sel.ElectricCostMult, sel.ThreatBase)))
	}
	if q := a.renderQueueLine(); q != "" {
		lines = append(lines, "", q)
	}

	lines = append(lines, "")
	curRoomDef, _ := data.RoomByID(a.state.CurrentRoom)
	lines = append(lines, HeaderStyle.Render(i18n.T("rooms.defense", curRoomDef.LocalName())))
	if cur := a.state.Rooms[a.state.CurrentRoom]; cur != nil {
		levels := map[string]int{
			"lock":    cur.LockLvl,
			"cctv":    cur.CCTVLvl,
			"wiring":  cur.WiringLvl,
			"cooling": cur.CoolingLvl,
			"armor":   cur.ArmorLvl,
		}
		for _, d := range defenseDims {
			lvl := levels[d.Dim]
			next := (lvl + 1) * 250
			tp := game.DefenseTPForLevel(lvl)
			style := DimStyle
			if lvl >= game.MaxDefenseLevel {
				style = lipgloss.NewStyle().Foreground(OppGreen)
			}
			tpSuffix := ""
			if tp > 0 {
				tpSuffix = fmt.Sprintf(" + %d TP", tp)
			}
			lines = append(lines, style.Render(fmt.Sprintf("  [%s] %-8s  lv %d/%d   next %s%s",
				d.Key, i18n.T(d.I18n), lvl, game.MaxDefenseLevel, game.FmtBTCInt(next), tpSuffix)))
		}
	}
	return PanelStyle.Width(fitWidth(100, a.w)).Render(strings.Join(lines, "\n"))
}

func (a App) handleRoomsKey(key string) (tea.Model, tea.Cmd) {
	rooms := data.Rooms()
	switch key {
	case "up", "k":
		if a.roomsCursor > 0 {
			a.roomsCursor--
		}
	case "down", "j":
		if a.roomsCursor < len(rooms)-1 {
			a.roomsCursor++
		}
	case "u":
		if a.roomsCursor < len(rooms) {
			sel := rooms[a.roomsCursor]
			if err := a.state.ApplyCommand(game.Command{Action: "unlock_room", ID: sel.ID}); err != nil {
				a = a.withStatus(i18n.T("status.error_prefix") + err.Error())
			} else {
				a = a.withStatus(i18n.T("status.unlocked", sel.LocalName()))
			}
		}
	case "Q":
		if a.roomsCursor < len(rooms) {
			sel := rooms[a.roomsCursor]
			cmd := game.Command{Action: "queue_add", Queued: &game.Command{Action: "unlock_room", ID: sel.ID}}
			if err := a.state.ApplyCommand(cmd); err != nil {
				a = a.withStatus(i18n.T("status.error_prefix") + err.Error())
			} else {
				a = a.withStatus(i18n.T("status.queued", sel.LocalName()))
			}
		}
	case "X":
		_ = a.state.ApplyCommand(game.Command{Action: "queue_clear"})
		a = a.withStatus(i18n.T("status.queue_cleared"))
	case "enter":
		if a.roomsCursor < len(rooms) {
			sel := rooms[a.roomsCursor]
			if err := a.state.ApplyCommand(game.Command{Action: "switch_room", ID: sel.ID}); err != nil {
				a = a.withStatus(i18n.T("status.error_prefix") + err.Error())
			} else {
				a = a.withStatus(i18n.T("status.now_in", sel.LocalName()))
			}
		}
	case "l", "c", "w", "o", "a":
		dim := ""
		label := ""
		for _, d := range defenseDims {
			if d.Key == key {
				dim = d.Dim
				label = i18n.T(d.I18n)
			}
		}
		if dim != "" {
			if err := a.state.ApplyCommand(game.Command{Action: "upgrade_defense", Dim: dim}); err != nil {
				a = a.withStatus(i18n.T("status.error_prefix") + err.Error())
			} else {
				a = a.withStatus(i18n.T("status.defense_up", label))
			}
		}
	case "esc":
		a.view = viewDashboard
	}
	return a, nil
}

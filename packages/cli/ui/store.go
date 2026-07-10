package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/data"
	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/game"
	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/i18n"
)

// storeBuyCooldown stops auto-repeat on a held `b` key from buying dozens of
// GPUs by accident. 400ms is long enough to block keyboard repeat (~20/s)
// but short enough that intentional repeated presses still feel snappy.
const storeBuyCooldown = 400 * time.Millisecond

func storeCatalog(balance float64) []data.GPUDef {
	all := data.GPUs()
	out := []data.GPUDef{}
	for _, g := range all {
		if balance >= float64(g.Price)*0.15 || g.Tier == "trash" || g.Tier == "common" {
			out = append(out, g)
		}
	}
	return out
}

func (a App) renderStore() string {
	cat := storeCatalog(a.state.BTC)
	lines := []string{TitleStyle.Render(i18n.T("store.title"))}
	lines = append(lines, DimStyle.Render(i18n.T("store.help")))
	lines = append(lines, "")

	for i, g := range cat {
		marker := "  "
		if i == a.storeCursor {
			marker = TitleStyle.Render("▶ ")
		}
		affordable := a.state.BTC >= float64(g.Price)
		priceStyle := BTCStyle
		if !affordable {
			priceStyle = DimStyle
		}
		name := g.LocalName()
		if !affordable {
			name = DimStyle.Render(name)
		}
		lines = append(lines, fmt.Sprintf("%s%-32s  %-9s  %s",
			marker,
			name,
			priceStyle.Render(game.FmtBTCInt(g.Price)),
			DimStyle.Render(fmt.Sprintf("%s   %.0fV   %dh",
				i18n.T("label.eff", game.FmtBTC(g.Efficiency*game.MiningScale)), g.PowerDraw, g.DurabilityHours)),
		))
	}

	lines = append(lines, "")
	if a.storeCursor < len(cat) {
		sel := cat[a.storeCursor]
		lines = append(lines, lipgloss.NewStyle().Foreground(AccentPurple).Italic(true).Render("  "+sel.LocalFlavor()))
	}
	if q := a.renderQueueLine(); q != "" {
		lines = append(lines, "", q)
	}
	return PanelStyle.Width(fitWidth(90, a.w)).Render(strings.Join(lines, "\n"))
}

// renderQueueLine summarizes pending queued orders for store/rooms views.
// Empty string when nothing is queued.
func (a App) renderQueueLine() string {
	if len(a.state.Queue) == 0 {
		return ""
	}
	labels := make([]string, 0, len(a.state.Queue))
	for _, cmd := range a.state.Queue {
		labels = append(labels, a.state.QueueOrderLabel(cmd))
	}
	return DimStyle.Render("  " + i18n.T("queue.line", len(a.state.Queue), strings.Join(labels, " → ")))
}

func (a App) handleStoreKey(key string) (tea.Model, tea.Cmd) {
	cat := storeCatalog(a.state.BTC)
	switch key {
	case "up", "k":
		if a.storeCursor > 0 {
			a.storeCursor--
		}
	case "down", "j":
		if a.storeCursor < len(cat)-1 {
			a.storeCursor++
		}
	case "b", "enter":
		if a.storeCursor < len(cat) {
			if time.Since(a.lastBuyAt) < storeBuyCooldown {
				return a, nil
			}
			a.lastBuyAt = time.Now()
			sel := cat[a.storeCursor]
			if err := a.state.ApplyCommand(game.Command{Action: "buy_gpu", ID: sel.ID}); err != nil {
				a = a.withStatus(i18n.T("status.error_prefix") + err.Error())
			} else {
				a = a.withStatus(i18n.T("status.order", sel.LocalName()))
			}
		}
	case "Q":
		if a.storeCursor < len(cat) {
			if time.Since(a.lastBuyAt) < storeBuyCooldown {
				return a, nil
			}
			a.lastBuyAt = time.Now()
			sel := cat[a.storeCursor]
			cmd := game.Command{Action: "queue_add", Queued: &game.Command{Action: "buy_gpu", ID: sel.ID}}
			if err := a.state.ApplyCommand(cmd); err != nil {
				a = a.withStatus(i18n.T("status.error_prefix") + err.Error())
			} else {
				a = a.withStatus(i18n.T("status.queued", sel.LocalName()))
			}
		}
	case "X":
		_ = a.state.ApplyCommand(game.Command{Action: "queue_clear"})
		a = a.withStatus(i18n.T("status.queue_cleared"))
	case "esc":
		a.view = viewDashboard
	}
	return a, nil
}

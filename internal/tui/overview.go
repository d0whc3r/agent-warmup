package tui

import "fmt"

func (m model) overview(w int) part {
	var p part
	switch {
	case m.snap == nil && m.busy != jobRefresh:
		p.lines = []string{"", m.st.warn.Render("  Status unavailable. Press u to retry.")}
	case m.snap == nil:
		p.lines = []string{"", m.st.dim.Render("  Waiting for scheduler status")}
	case !m.snap.Active:
		p.lines = []string{
			"", m.st.brand.Render("  Get started") + "   Scheduled warmups use real quota.",
			"  1  Choose agents with ↑ ↓ and space. Use d to detect each CLI.",
			"  2  Edit hours with Enter. Press Esc to return, then a to apply.",
		}
	case m.unapplied:
		p.lines = []string{"", m.st.warn.Render("  Changes saved. Press a to update the running schedule.")}
	default:
		p.lines = []string{"", m.st.brand.Render("  Overview") + fmt.Sprintf("   %d of %d agents enabled", len(m.cfg.Enabled()), len(m.lanes))}
	}

	p.lines = append(p.lines, "", m.st.dim.Render("  Agents       State    Hours    Session usage"))
	for i, lane := range m.lanes {
		mark := " "
		if i == m.sel {
			mark = markSelected
		}
		name := fmt.Sprintf("%s %-11s", mark, lane.ID)
		if i == m.sel {
			name = m.st.brand.Render(name)
		}
		row := name + m.st.dim.Render("  "+markOff+" off")
		if lane.Enabled {
			row = name + m.st.good.Render("  "+markOn+" on") + "     " + workText(m.cfg.Providers[lane.ID]) + "    " + m.usage[lane.ID].Session
		}
		p.zones = append(p.zones, zone{kind: zoneLane, y: len(p.lines), w: w, index: i})
		p.lines = append(p.lines, row)
	}
	p.lines = truncLines(p.lines, w)
	return p
}

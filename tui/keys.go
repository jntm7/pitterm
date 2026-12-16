package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// onKey routes one key press. q and ctrl+c quit from anywhere and r retries failed loads. Every arrow has a vim
// twin: h is ←, j is ↓, k is ↑ and l is →. On the session screen the view keys take over; elsewhere ←/→ move
// between columns, Tab switches branch, and the rest move the cursor of the active column.
func (m *Model) onKey(k tea.KeyMsg) tea.Cmd {
	key := k.String()
	switch {
	case key == "q" || key == "ctrl+c":
		return m.quit()
	case key == "r":
		return m.retry()
	case m.inSession:
		m.sessionKey(key)
	case key == "left" || key == "h" || key == "esc" || key == "backspace":
		m.back()
	case key == "right" || key == "l":
		m.descend()
	case key == "enter":
		m.enter()
	case key == "tab":
		m.flip()
	default:
		m.move(key)
	}
	return nil
}

// isViewNumber reports whether key is one of the digits that name a view: "1" to "7".
func isViewNumber(key string) bool {
	return len(key) == 1 && key[0] >= '1' && key[0] < '1'+byte(len(hubTabInfo))
}

// sessionKey handles a key on the session screen: ←/→ (h/l) step through the views, Tab and shift+Tab cycle
// them, 1-7 jump, ↑/↓ (k/j) scroll the content, and Esc or Backspace go back to the navigation screen.
func (m *Model) sessionKey(key string) {
	n := len(hubTabInfo)
	switch {
	case key == "left" || key == "h":
		m.tab = max(m.tab-1, 0)
	case key == "right" || key == "l":
		m.tab = min(m.tab+1, hubTab(n-1))
	case key == "tab":
		m.tab = (m.tab + 1) % hubTab(n)
	case key == "shift+tab":
		m.tab = (m.tab + hubTab(n) - 1) % hubTab(n)
	case isViewNumber(key):
		m.tab = hubTab(key[0] - '1')
	case key == "esc" || key == "backspace":
		m.inSession = false
		m.scroll = 0
	default:
		m.scrollBy(key)
	}
}

// scrollBy scrolls the session content for a ↑/↓ (k/j) key, staying inside the page.
func (m *Model) scrollBy(key string) {
	if delta, ok := navDelta(key); ok {
		m.scroll = max(min(m.scroll+delta, m.maxScroll(m.bodyHeight())), 0)
	}
}

// back moves one column to the left. The earlier columns keep their cursors.
func (m *Model) back() {
	if m.depth > 0 {
		m.depth--
	}
}

// descend moves one column to the right, if the next column has something to show.
// It stops at the last column: → and l never open a session.
func (m *Model) descend() {
	if m.depth < maxDepth && m.canEnter(m.path()[m.depth+1]) {
		m.depth++
	}
}

// enter is Enter: it descends like →, and in the sessions column it opens the highlighted session.
func (m *Model) enter() {
	if m.depth == maxDepth && m.lens == lensRaces {
		if _, ok := m.curSession(); ok {
			m.inSession, m.scroll = true, 0
		}
		return
	}
	m.descend()
}

// canEnter reports whether a column has a row, or is about to, so the cursor has somewhere to go.
// A failed or empty column stays a preview: its message and the r key are already on screen.
func (m Model) canEnter(c colID) bool {
	ready := func(st status, n int) bool { return st == loading || (st == loaded && n > 0) }
	switch c {
	case colRaces:
		return ready(m.races.st, len(m.races.items))
	case colSessions:
		return ready(m.sessions.st, len(m.sessions.items))
	case colTeams:
		return ready(m.teams.st, len(m.teamNames()))
	case colDrivers:
		return len(m.driversOf(m.driverTeam)) > 0
	}
	return false
}

// flip is Tab. In the first two columns it switches between a season's races and its teams.
func (m *Model) flip() {
	if m.depth > 1 {
		return
	}
	if m.lens == lensRaces {
		m.lens = lensTeams
	} else {
		m.lens = lensRaces
	}
}

// move applies a cursor key (↑/↓ or k/j) to the active column.
func (m *Model) move(key string) {
	switch m.active() {
	case colSeasons:
		m.seasonP.nav(key, len(m.seasons))
	case colRaces:
		m.raceP.nav(key, len(m.races.items))
	case colSessions:
		m.sessionP.nav(key, len(m.sessions.items))
	case colTeams:
		m.teamP.nav(key, len(m.teamNames()))
	case colDrivers:
		m.driverP.nav(key, len(m.driversOf(m.driverTeam)))
	}
}

package tui

// picker is a list cursor plus the first visible row, so long lists scroll smoothly.
type picker struct{ cur, top int }

// nav moves the cursor for a navigation key and reports whether it changed.
func (p *picker) nav(key string, n int) bool {
	delta, ok := navDelta(key)
	if !ok || n == 0 {
		return false
	}
	before := p.cur
	p.cur = max(min(p.cur+delta, n-1), 0)
	return p.cur != before
}

// navDelta maps a key name to how far it moves a cursor: one row up or down. The vim keys j and k twin the arrows.
func navDelta(key string) (int, bool) {
	switch key {
	case "up", "k":
		return -1, true
	case "down", "j":
		return 1, true
	}
	return 0, false
}

// clamp keeps cur inside [0, n) and scrolls top so the cursor row is visible in h rows.
func (p *picker) clamp(n, h int) {
	p.cur = max(min(p.cur, n-1), 0)
	h = max(h, 1)
	if p.cur < p.top {
		p.top = p.cur
	}
	if p.cur >= p.top+h {
		p.top = p.cur - h + 1
	}
	p.top = max(min(p.top, max(n-h, 0)), 0)
}

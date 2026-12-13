package update

// checkLastAttempt は入れ替えの記録（pending.json）の版が今の版より新しいままなら、前回の入れ替えが完了しなかったとして
// 失敗に出す。記録は消さない（結果の報告 updatecore が、報告してから消す）。
func (m *Manager) checkLastAttempt() {
	p, ok, err := m.pending.Load()
	if err != nil || !ok || !IsNewer(m.current, p.To) {
		return
	}
	m.log.Warn("前回の更新の入れ替えが完了していません", "version", p.To, "current", m.current)
	m.failure = &Failure{Version: p.To, Message: interruptedMessage, interrupted: true}
}

// Current はいま実行している版。
func (m *Manager) Current() string { return m.current }

// LoadPending は入れ替えの記録を読む（無ければ ok=false。壊れた記録は捨てて ok=false）。
func (m *Manager) LoadPending() (p Pending, ok bool) {
	if m.pending == nil {
		return Pending{}, false
	}
	p, ok, err := m.pending.Load()
	if err != nil {
		m.log.Warn("更新の記録を読めません。捨てます")
		_ = m.pending.Clear()
		return Pending{}, false
	}
	return p, ok
}

// ClearPending は入れ替えの記録を消す。
func (m *Manager) ClearPending() {
	if m.pending != nil {
		_ = m.pending.Clear()
	}
}

// SetOffered は更新の確認で見つかった新しい版を覚える（nil は「更新なし」）。
func (m *Manager) SetOffered(rel *Release) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.offered = rel
}

// Offered は覚えている新しい版。「あとで」にした版でも返す（利用者が手動で確認して入れる場合に使う）。
func (m *Manager) Offered() (Release, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.offered == nil {
		return Release{}, false
	}
	return *m.offered, true
}

// Skip は「あとで」にした版を覚える（次の起動まで IsSkipped が true）。
func (m *Manager) Skip(version string) { m.setSkipped(version, true) }

// Unskip は「あとで」を取り消す（手動の確認で、同じ版をもう一度見せるとき）。
func (m *Manager) Unskip(version string) { m.setSkipped(version, false) }

func (m *Manager) setSkipped(version string, v bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if v {
		m.skipped[version] = true
	} else {
		delete(m.skipped, version)
	}
}

// IsSkipped は version が「あとで」にした版か。
func (m *Manager) IsSkipped(version string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.skipped[version]
}

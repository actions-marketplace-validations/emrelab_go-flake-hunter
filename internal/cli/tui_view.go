package cli

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/emrelab/go-flake-hunter/internal/domain"
	"github.com/emrelab/go-flake-hunter/internal/report"
)

type tuiRow struct {
	text, right, style string
	selected           bool
}

const tuiAccent = "38;2;0;173;216"
const tuiText = "38;2;232;230;223"
const tuiDim = "38;2;165;163;156"
const tuiGreen = "38;2;114;214;160"
const tuiAmber = "38;2;242;198;109"
const tuiRed = "38;2;242;139;130"
const tuiBackground = "48;2;25;25;25"
const tuiSelection = "48;2;48;49;46"

func tuiClip(text string, width int) string {
	text = displayText(text)
	if width < 1 {
		return ""
	}
	used := 0
	for i, r := range text {
		size := utf8.RuneLen(r)
		// UI glyphs have one cell. Other Unicode is bounded conservatively by bytes.
		if r >= 0x2500 && r <= 0x28ff || r == '›' || r == '•' || r == '—' || r == '▏' {
			size = 1
		}
		if used+size > width {
			return text[:i]
		}
		used += size
	}
	return text
}

func (m *tuiApp) view(color bool) string {
	w, h := m.width, m.height
	if w < 1 || h < 1 {
		return ""
	}
	if w < 60 || h < 20 {
		message := fmt.Sprintf("Resize to at least 60x20 (now %dx%d). q quits; Ctrl+C stops a task.", w, h)
		return "\x1b[H\x1b[2J" + tuiClip(message, max(1, w-1))
	}
	rows := make([]tuiRow, h)
	put := func(n int, text, style string) {
		if n >= 0 && n < h {
			rows[n] = tuiRow{text: text, style: style}
		}
	}
	put(1, "◈  GO FLAKE HUNTER", tuiAccent)
	rows[1].right = Version
	put(2, tuiProjectName(m.root)+"  /  .", tuiDim)
	tabs := []string{"1 Overview", "2 Findings", "3 Activity", "4 Settings"}
	for i := range tabs {
		if i == m.page {
			tabs[i] = "[ " + tabs[i] + " ]"
		}
	}
	put(4, strings.Join(tabs, "   "), tuiText)
	put(5, strings.Repeat("─", w-4), tuiDim)
	end := h - 5
	if m.help {
		m.helpRows(rows, end)
	} else if m.editing != "" {
		m.editorRows(rows, end)
	} else if m.confirm != "" {
		title := "Stop the running task and exit?"
		detail := "The engine will save any partial scan evidence before the terminal closes."
		if m.confirm == "compile" {
			title = "Write the previewed regression test?"
			detail = "Creates a build-tagged Go test in the recorded package. User-owned files are protected."
		}
		put(8, title, tuiAmber)
		put(10, detail, tuiText)
		put(12, "y  Confirm       n / Esc  Cancel", tuiAccent)
	} else {
		switch m.page {
		case 0:
			m.overviewRows(rows, end)
		case 1:
			m.findingRows(rows, end)
		case 2:
			m.activityRows(rows, end)
		case 3:
			m.settingsRows(rows, end)
		}
	}
	put(h-4, strings.Repeat("─", w-4), tuiDim)
	status := m.notice
	style := tuiDim
	if m.task != nil {
		spin := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}[m.frame%10]
		status = spin + " " + tuiActionName(m.task.kind) + "  •  " + time.Since(m.task.started).Round(time.Second).String() + "  •  Ctrl+C to stop"
		style = tuiAccent
	} else if m.lastAction != "" {
		style = tuiGreen
		if m.lastCode != 0 {
			style = tuiAmber
		}
	}
	put(h-3, tuiDisplayPaths(status, m.root), style)
	hints := "↑↓ / j k navigate   Enter select   Tab next view   ? help"
	if m.page == 1 {
		hints = "↑↓ select   Enter details   / filter   r replay   g preview test"
		if m.detail {
			hints = "↑↓ scroll   ←→ pan   r replay   g preview   Esc back"
		}
	}
	if m.page == 2 {
		hints = "↑↓ scroll   PgUp/PgDn page   End follow   c stop task"
		if m.previewView {
			hints = "↑↓ scroll source   ←→ pan   w write regression   Esc back"
		}
	}
	if m.page == 3 {
		hints = "↑↓ select   Enter edit/toggle   Ctrl+R start scan"
	}
	if m.editing != "" {
		hints = "← → move   Ctrl+U clear left   Enter apply   Esc cancel"
	}
	if m.confirm != "" {
		hints = "y confirm   n / Esc cancel"
	}
	put(h-1, hints, tuiDim)
	rows[h-1].right = "q quit"
	if m.editing != "" || m.confirm != "" {
		rows[h-1].right = "esc cancel"
	}
	if m.help {
		rows[h-1].text = "↑↓ scroll help   Enter / Esc close"
		rows[h-1].right = "q close"
	}
	var frame strings.Builder
	frame.WriteString("\x1b[H")
	for i, row := range rows {
		style := row.style
		if style == "" {
			style = tuiText
		}
		if row.selected {
			style = "1;" + tuiText + ";" + tuiSelection
		}
		if color {
			frame.WriteString("\x1b[" + style + "m")
			if !row.selected {
				frame.WriteString("\x1b[" + tuiBackground + "m")
			}
		}
		frame.WriteString("\x1b[2K")
		available := w - 4
		if row.right != "" {
			available -= len(row.right) + 3
		}
		if i == 4 && color {
			frame.WriteString("  ")
			for j, tab := range tabs {
				if j > 0 {
					frame.WriteString("   ")
				}
				if j == m.page {
					frame.WriteString("\x1b[1;" + tuiAccent + "m")
				}
				frame.WriteString(tab)
				if j == m.page {
					frame.WriteString("\x1b[0;" + tuiText + ";" + tuiBackground + "m")
				}
			}
		} else {
			frame.WriteString("  " + tuiClip(row.text, available))
		}
		if row.right != "" {
			_, _ = fmt.Fprintf(&frame, "\x1b[%dG", max(1, w-len(row.right)-1))
			frame.WriteString(tuiClip(row.right, w/2))
		}
		if color {
			frame.WriteString("\x1b[0m")
		}
		if i < h-1 {
			frame.WriteString("\r\n")
		}
	}
	return frame.String()
}

func (m *tuiApp) overviewRows(rows []tuiRow, end int) {
	rows[7] = tuiRow{text: "WORKSPACE", style: tuiAccent}
	version := m.goVersion
	if version == "" {
		version = "Go not discovered"
	}
	rows[8] = tuiRow{text: fmt.Sprintf("%d packages   ·   %d findings", len(m.dirs), len(m.findings)), style: tuiText}
	rows[9] = tuiRow{text: "Target  " + tuiDisplayPaths(strings.Join(m.config.targets, ", "), m.root), style: tuiDim}
	rows[11] = tuiRow{text: "ACTIONS", style: tuiAccent}
	rows[10] = tuiRow{text: fmt.Sprintf("%s  ·  %d runs  ·  %s", version, m.config.budget, m.config.timeout), style: tuiDim}
	items := []string{"Start a scan", "Browse findings", "Replay a finding", "Preview a regression test", "Check environment", "Scan settings", "Quit"}
	// Scroll the menu on compact terminals; the selected action always stays visible.
	visible := max(1, end-12)
	start := max(0, m.menu-visible+1)
	for i := start; i < len(items) && 12+i-start < end; i++ {
		prefix := "  "
		if i == m.menu {
			prefix = "› "
		}
		label := items[i]
		n := 12 + i - start
		rows[n].text, rows[n].selected, rows[n].style = prefix+label, i == m.menu, tuiText
	}
}

func (m *tuiApp) findingRows(rows []tuiRow, end int) {
	filtered := m.filtered()
	if m.detail {
		f, ok := m.chosen()
		if !ok {
			m.detail = false
			return
		}
		var text strings.Builder
		_ = report.Text(&text, f.capsule)
		lines := append([]string{"Capsule: " + f.path}, strings.Split(text.String(), "\n")...)
		rows[7] = tuiRow{text: f.capsule.Target.Victim, style: tuiAccent, right: string(f.capsule.Status)}
		m.detailScroll = min(m.detailScroll, max(0, len(lines)-(end-9)))
		for i, line := range lines[m.detailScroll:] {
			if 9+i >= end {
				break
			}
			rows[9+i] = tuiRow{text: tuiPan(tuiDisplayPaths(line, m.root), m.horizontal), style: tuiText}
		}
		return
	}
	label := fmt.Sprintf("Stored findings  %d / %d", len(filtered), len(m.findings))
	if m.filter != "" {
		label += "  •  filter: " + m.filter
	}
	rows[7] = tuiRow{text: label, style: tuiAccent}
	if m.intent != "" {
		rows[8] = tuiRow{text: "Choose a finding to " + m.intent + ". Enter continues.", style: tuiDim}
	}
	if len(filtered) == 0 {
		message := "No findings yet. Press n to start a scan."
		if m.filter != "" {
			message = "No findings match this filter. Press / to change it."
		}
		rows[10] = tuiRow{text: message, style: tuiDim}
		return
	}
	visible := max(1, (end-10)/2)
	start := max(0, m.selected-visible+1)
	for i := start; i < len(filtered) && i < start+visible; i++ {
		f := m.findings[filtered[i]].capsule
		name := f.Target.Victim
		if name == "" {
			name = f.ID
		}
		prefix := "  "
		if i == m.selected {
			prefix = "› "
		}
		style := tuiText
		switch f.Status {
		case domain.StatusConfirmed:
			style = tuiRed
		case domain.StatusSuspected, domain.StatusPartial:
			style = tuiAmber
		}
		n := 10 + (i-start)*2
		rows[n] = tuiRow{text: prefix + name, right: "[" + strings.ToUpper(string(f.Status)) + "]  " + string(f.Kind), style: style, selected: i == m.selected}
		info := "  " + f.Target.Package
		if f.Observation.Runs > 0 {
			info += fmt.Sprintf("  •  %d/%d failed", f.Observation.Failures, f.Observation.Runs)
		}
		rows[n+1] = tuiRow{text: info, style: tuiDim}
	}
}

func (m *tuiApp) activityRows(rows []tuiRow, end int) {
	logs := m.lastLogs
	progress := domain.ScanProgress{}
	if m.task != nil {
		logs, progress = m.task.snapshot()
	}
	title := "Activity"
	if m.previewView {
		title = "Regression source preview"
	}
	rows[7] = tuiRow{text: title, style: tuiAccent}
	start := 9
	if m.task != nil && progress.Total > 0 {
		rows[8] = tuiRow{text: fmt.Sprintf("Packages %d/%d  •  Runs %d/%d  •  %s", progress.Completed, progress.Total, progress.Runs, progress.MaxRuns, progress.Elapsed.Round(time.Second)), style: tuiText}
		keys := make([]string, 0, len(progress.Active))
		for key := range progress.Active {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if start >= end-3 {
				break
			}
			rows[start] = tuiRow{text: "  " + tuiDisplayPaths(key, m.root) + "  →  " + tuiDisplayPaths(progress.Active[key], m.root), style: tuiDim}
			start++
		}
		start++
	}
	if m.previewView {
		logs = strings.Split(m.preview, "\n")
		f := m.previewFinding.capsule
		rows[8] = tuiRow{text: "PREVIEW ONLY — no file written  •  w write (confirmation)", style: tuiAmber}
		rows[9] = tuiRow{text: fmt.Sprintf("%s  •  %s  •  package: %s", f.Target.Victim, f.Kind, f.Target.Package), style: tuiDim}
		rows[10] = tuiRow{text: fmt.Sprintf("Source  •  horizontal offset %d  •  ←→ pan", m.horizontal), style: tuiDim}
		start = 11
	}
	visible := max(1, end-start)
	if m.previewView {
		m.scroll = min(m.scroll, max(0, len(logs)-visible))
		for i := m.scroll; i < len(logs) && i < m.scroll+visible; i++ {
			rows[start+i-m.scroll] = tuiRow{text: fmt.Sprintf("%4d │ %s", i+1, tuiPan(logs[i], m.horizontal)), style: tuiText}
		}
	} else {
		lines := tuiActivityLines(logs, m.root, m.width-4)
		m.scroll = min(m.scroll, max(0, len(lines)-visible))
		first := max(0, len(lines)-visible-m.scroll)
		for i := first; i < len(lines) && i < first+visible; i++ {
			rows[start+i-first] = lines[i]
		}
	}
	if len(logs) == 0 {
		rows[start] = tuiRow{text: "Task output appears here. No task output is mixed into the screen.", style: tuiDim}
	}
}

// Wrap activity messages into display rows while retaining the original logs.
// Source previews are deliberately excluded: their bytes must remain visible as-is.
func tuiActivityLines(logs []string, root string, width int) []tuiRow {
	var rows []tuiRow
	for _, raw := range logs {
		line := tuiDisplayPaths(raw, root)
		if len(rows) > 0 {
			rows = append(rows, tuiRow{})
		}
		style := tuiText
		prefix := "  "
		if strings.HasPrefix(line, "Scan: ") {
			if strings.Contains(line, "(exit 0)") {
				style = tuiGreen
			} else {
				style = tuiAmber
			}
			line = "SCAN COMPLETE  ·  " + strings.TrimPrefix(line, "Scan: ")
		} else if i := strings.Index(line, ": external dependencies"); i > 0 {
			for _, part := range tuiWrapLine("PACKAGE  "+line[:i], width) {
				rows = append(rows, tuiRow{text: part, style: tuiAccent})
			}
			line = strings.TrimSpace(line[i+2:])
		}
		for _, part := range tuiWrapLine(prefix+line, width) {
			rows = append(rows, tuiRow{text: part, style: style})
		}
	}
	return rows
}

func tuiWrapLine(line string, width int) []string {
	width = max(4, width)
	var result []string
	for len(line) > 0 {
		part := tuiClip(line, width)
		if len(part) == len(line) {
			return append(result, part)
		}
		if len(part) == 0 {
			break
		}
		if cut := strings.LastIndexByte(part, ' '); cut > width/3 {
			part = part[:cut]
		}
		result = append(result, part)
		line = "  " + strings.TrimLeft(line[len(part):], " ")
	}
	if len(result) == 0 {
		return []string{""}
	}
	return result
}

func (m *tuiApp) settingsRows(rows []tuiRow, end int) {
	rows[7] = tuiRow{text: "Scan settings", style: tuiAccent}
	rows[8] = tuiRow{text: "Session only. No configuration file is created.", style: tuiDim}
	labels := []string{"Target path / pattern", "Run budget", "Wall-clock budget", "Parallel packages", "Capsule directory", "Short tests", "Verify with race", "Reload workspace"}
	values := m.settingValues()
	visible := max(1, end-10)
	first := max(0, m.setting-visible+1)
	for i := first; i < len(labels) && i < first+visible; i++ {
		prefix := "  "
		if i == m.setting {
			prefix = "› "
		}
		rows[10+i-first] = tuiRow{text: fmt.Sprintf("%s%-24s %s", prefix, labels[i], tuiDisplayPaths(values[i], m.root)), selected: i == m.setting, style: tuiText}
	}
}

func (m *tuiApp) editorRows(rows []tuiRow, end int) {
	title := "Edit setting"
	hint := "Enter applies this value. Ctrl+U clears to the left of the cursor."
	if m.editing == "filter" {
		title = "Filter findings"
		hint = "Match a test name, package, class or status."
	}
	if m.editing == "env" {
		title = "Replay environment-dependent witness"
		hint = "Value is masked, never saved in settings, and excluded from task logs."
	}
	if m.editing == "setting" {
		title = "Edit " + []string{"target path / pattern", "run budget", "wall-clock budget", "parallel packages", "capsule directory", "short tests", "race verification", "workspace"}[m.setting]
	}
	rows[8] = tuiRow{text: title, style: tuiAccent}
	rows[10] = tuiRow{text: hint, style: tuiDim}
	before, after := m.input[:m.cursor], m.input[m.cursor:]
	if m.editing == "env" {
		before = strings.Repeat("*", utf8.RuneCountInString(before))
		after = strings.Repeat("*", utf8.RuneCountInString(after))
		if f, ok := m.chosen(); ok && len(f.capsule.Witness.EnvDiff) > 0 {
			rows[11] = tuiRow{text: "Key: " + f.capsule.Witness.EnvDiff[0], style: tuiDim}
		}
	}
	// Keep the caret in view for long paths and pasted values.
	for len(before) > m.width-12 {
		_, size := utf8.DecodeRuneInString(before)
		before = before[size:]
	}
	rows[13] = tuiRow{text: "> " + before + "▏" + after, style: tuiText, selected: true}
}

func (m *tuiApp) helpRows(rows []tuiRow, end int) {
	lines := []string{"Keyboard reference", "Project path:"}
	path := displayText(m.root)
	for path != "" {
		part := tuiClip(path, m.width-6)
		if part == "" {
			break
		}
		lines = append(lines, "  "+part)
		path = path[len(part):]
	}
	lines = append(lines, "", "Tab / Shift+Tab    Change view", "1 2 3 4            Jump to a view", "↑ ↓ or j k         Navigate / scroll", "Enter              Open a finding or edit a setting", "n / Ctrl+R         Start a scan using the visible settings", "d                  Check environment (no target tests)", "f                  Browse stored findings", "/                  Filter findings", "r / g              Replay / preview the selected finding", "w                  Write a previewed regression (confirmation)", "Ctrl+C / c         Cancel a running task safely", "q                  Quit; running tasks require confirmation", "Esc                Back / cancel an editor", "", "Clipboard paste is accepted only inside an input field.")
	m.helpScroll = min(m.helpScroll, max(0, len(lines)-(end-7)))
	for i, line := range lines[m.helpScroll:] {
		if 7+i >= end {
			break
		}
		rows[7+i] = tuiRow{text: line, style: tuiText}
	}
}

func tuiActionName(kind string) string {
	switch kind {
	case "workspace":
		return "Loading workspace"
	case "scan":
		return "Scanning packages"
	case "doctor":
		return "Checking environment"
	case "replay":
		return "Replaying witness"
	case "preview":
		return "Preparing source preview"
	case "compile":
		return "Writing regression test"
	}
	return kind
}

func tuiPan(text string, offset int) string {
	if offset < 1 {
		return text
	}
	runes := []rune(displayText(text))
	return "‹ " + string(runes[min(offset, len(runes)):])
}

// tuiDisplayPaths shortens paths under the workspace for display only. It does
// not alter saved logs, command arguments, or the source shown for approval.
func tuiDisplayPaths(text, root string) string {
	if !filepath.IsAbs(root) || filepath.Dir(root) == root {
		return text
	}
	root = filepath.Clean(root)
	var out strings.Builder
	for pos := 0; pos < len(text); {
		offset := strings.Index(text[pos:], root)
		if offset < 0 {
			out.WriteString(text[pos:])
			break
		}
		i := pos + offset
		end := i + len(root)
		beforeOK := i == 0 || !tuiPathChar(text[i-1])
		afterOK := end == len(text) || text[end] == '/' || text[end] == '\\' || !tuiPathChar(text[end])
		if beforeOK && afterOK {
			out.WriteString(text[pos:i])
			out.WriteByte('.')
			pos = end
		} else {
			out.WriteString(text[pos : i+1])
			pos = i + 1
		}
	}
	return out.String()
}

func tuiPathChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '-' || b == '.' || b == '/' || b == '\\' || b >= 0x80
}

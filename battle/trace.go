package battle

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sao/types"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

type TraceEntitySnapshot struct {
	UUID   string         `json:"uuid"`
	Name   string         `json:"name"`
	Side   int            `json:"side"`
	IsAuto bool           `json:"is_auto"`
	Stats  map[string]int `json:"stats"`
}

type TraceTrigger struct {
	Event       string `json:"event"`
	Source      string `json:"source"`
	Target      string `json:"target"`
	ResultCount int    `json:"result_count"`
}

type TraceEvent struct {
	Turn        int            `json:"turn"`
	Actor       string         `json:"actor"`
	Action      string         `json:"action"`
	Target      string         `json:"target,omitempty"`
	Detail      string         `json:"detail,omitempty"`
	RawDamage   int            `json:"raw_damage,omitempty"`
	FinalDamage int            `json:"final_damage,omitempty"`
	Dodged      bool           `json:"dodged,omitempty"`
	TargetHP    string         `json:"target_hp,omitempty"`
	Triggers    []TraceTrigger `json:"triggers,omitempty"`
}

type TraceResult struct {
	WonSide    int      `json:"won_side"`
	RunAway    bool     `json:"run_away"`
	TotalTurns int      `json:"total_turns"`
	Winners    []string `json:"winners"`
}

type FightTrace struct {
	FightID   string                `json:"fight_id"`
	Location  string                `json:"location"`
	StartedAt time.Time             `json:"started_at"`
	EndedAt   time.Time             `json:"ended_at,omitempty"`
	Entities  []TraceEntitySnapshot `json:"entities"`
	Events    []TraceEvent          `json:"events"`
	Result    *TraceResult          `json:"result,omitempty"`
}

var tracedStats = []struct {
	stat types.Stat
	name string
}{
	{types.STAT_HP, "HP"},
	{types.STAT_MANA, "MANA"},
	{types.STAT_AD, "AD"},
	{types.STAT_AP, "AP"},
	{types.STAT_DEF, "DEF"},
	{types.STAT_MR, "MR"},
	{types.STAT_SPD, "SPD"},
	{types.STAT_AGL, "AGL"},
	{types.STAT_LETHAL, "LETHAL"},
	{types.STAT_LETHAL_PERCENT, "LETHAL_PCT"},
	{types.STAT_MAGIC_PEN, "MPEN"},
	{types.STAT_MAGIC_PEN_PERCENT, "MPEN_PCT"},
	{types.STAT_ATK_VAMP, "ATK_VAMP"},
	{types.STAT_OMNI_VAMP, "OMNI_VAMP"},
	{types.STAT_HEAL_POWER, "HEAL_POWER"},
	{types.STAT_HEAL_SELF, "HEAL_SELF"},
}

func (f *Fight) ShortID() string {
	id := f.FightID.String()
	if len(id) >= 8 {
		return id[:8]
	}
	return id
}

func (f *Fight) UpdateKey() string {
	if f.FightID == uuid.Nil {
		return ""
	}
	return "fight:" + f.FightID.String()
}

func (f *Fight) AddLog(line string) {
	if line == "" {
		return
	}
	f.mu.Lock()
	f.TurnLog = append(f.TurnLog, line)
	f.mu.Unlock()
}

func (f *Fight) DrainTurnLog() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.TurnLog) == 0 {
		return nil
	}
	out := make([]string, len(f.TurnLog))
	copy(out, f.TurnLog)
	f.TurnLog = f.TurnLog[:0]
	return out
}

func (f *Fight) FormatStatusSummary() string {
	type row struct {
		side int
		name string
		line string
	}
	rows := make([]row, 0, len(f.Entities))
	for _, entry := range f.Entities {
		ent := entry.Entity
		hp := max(0, ent.GetCurrentHP())
		maxHP := ent.GetStat(types.STAT_HP)
		icon := "🔴"
		if entry.Side == 0 {
			icon = "🟢"
		}
		if hp == 0 {
			icon = "💀"
		}

		var parts []string
		parts = append(parts, fmt.Sprintf("%s **%s**: `%d/%d HP`", icon, ent.GetName(), hp, maxHP))
		if !types.HasFlag(ent.GetFlags(), types.ENTITY_AUTO) {
			parts = append(parts, fmt.Sprintf("`%d/%d MP`", ent.GetCurrentMana(), ent.GetStat(types.STAT_MANA)))
		}
		if sh := ent.GetEffectByType(types.EFFECT_SHIELD); sh != nil && sh.Value > 0 {
			parts = append(parts, fmt.Sprintf("🛡️`%d`", sh.Value))
		}
		rows = append(rows, row{
			side: entry.Side,
			name: ent.GetName(),
			line: strings.Join(parts, " | "),
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].side != rows[j].side {
			return rows[i].side < rows[j].side
		}
		return rows[i].name < rows[j].name
	})
	lines := make([]string, len(rows))
	for i, r := range rows {
		lines[i] = r.line
	}
	return strings.Join(lines, "\n")
}

func (f *Fight) initTrace() {
	locName := ""
	if f.Location != nil {
		locName = f.Location.Name
	}
	snaps := make([]TraceEntitySnapshot, 0, len(f.Entities))
	for _, entry := range f.Entities {
		stats := make(map[string]int, len(tracedStats))
		for _, s := range tracedStats {
			if v := entry.Entity.GetStat(s.stat); v != 0 {
				stats[s.name] = v
			}
		}
		snaps = append(snaps, TraceEntitySnapshot{
			UUID:   entry.Entity.GetUUID().String(),
			Name:   entry.Entity.GetName(),
			Side:   entry.Side,
			IsAuto: types.HasFlag(entry.Entity.GetFlags(), types.ENTITY_AUTO),
			Stats:  stats,
		})
	}
	f.Trace = &FightTrace{
		FightID:   f.FightID.String(),
		Location:  locName,
		StartedAt: time.Now(),
		Entities:  snaps,
		Events:    make([]TraceEvent, 0),
	}
}

func (f *Fight) recordTrigger(event types.SkillTrigger, source, target types.Entity, resultCount int) {
	if f.Trace == nil {
		return
	}
	f.mu.Lock()
	f.pendingTriggers = append(f.pendingTriggers, TraceTrigger{
		Event:       fmt.Sprintf("%d", event),
		Source:      source.GetName(),
		Target:      target.GetName(),
		ResultCount: resultCount,
	})
	f.mu.Unlock()
}

func (f *Fight) recordTraceEvent(ev TraceEvent) {
	if f.Trace == nil {
		return
	}
	f.mu.Lock()
	if len(f.pendingTriggers) > 0 {
		ev.Triggers = make([]TraceTrigger, len(f.pendingTriggers))
		copy(ev.Triggers, f.pendingTriggers)
		f.pendingTriggers = f.pendingTriggers[:0]
	}
	f.Trace.Events = append(f.Trace.Events, ev)
	f.mu.Unlock()
}

func (f *Fight) FinalizeTrace(runAway bool) string {
	if f.Trace == nil {
		return ""
	}
	f.mu.Lock()
	f.Trace.EndedAt = time.Now()
	totalTurns := 0
	for _, entry := range f.Entities {
		totalTurns += entry.Turn
	}
	sides := f.SidesLeft()
	wonSide := -1
	winners := make([]string, 0)
	if !runAway && len(sides) == 1 {
		wonSide = sides[0]
		for _, ent := range f.FromSide(wonSide) {
			winners = append(winners, ent.GetName())
		}
	}
	f.Trace.Result = &TraceResult{
		WonSide:    wonSide,
		RunAway:    runAway,
		TotalTurns: totalTurns,
		Winners:    winners,
	}
	dataBytes, err := json.MarshalIndent(f.Trace, "", "  ")
	f.mu.Unlock()
	if err != nil {
		fmt.Println("fight trace marshal error:", err)
		return ""
	}

	dir := filepath.Join("logs", "fights")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Println("fight trace mkdir error:", err)
		return ""
	}
	fileName := fmt.Sprintf("%s_%s.json", f.Trace.StartedAt.Format("20060102_150405"), f.ShortID())
	outPath := filepath.Join(dir, fileName)
	if err := os.WriteFile(outPath, dataBytes, 0o644); err != nil {
		fmt.Println("fight trace write error:", err)
		return ""
	}
	return outPath
}

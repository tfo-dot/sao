package inventory

import (
	"fmt"
	"sao/types"
	"strings"

	"github.com/google/uuid"
)

var AVAILABLE_SKILLS = map[types.SkillPath]map[int][]types.PlayerSkillUpgradable{
	types.PathDamage: {
		1: []types.PlayerSkillUpgradable{DMG_LVL_1},
		2: []types.PlayerSkillUpgradable{DMG_LVL_2},
		3: []types.PlayerSkillUpgradable{DMG_LVL_3},
		4: []types.PlayerSkillUpgradable{DMG_LVL_4},
		5: []types.PlayerSkillUpgradable{DMG_LVL_5},
		6: []types.PlayerSkillUpgradable{DMG_LVL_6},
		10: []types.PlayerSkillUpgradable{
			DMG_ULT_1,
			DMG_ULT_2,
		},
	},
	types.PathEndurance: {
		1: []types.PlayerSkillUpgradable{END_LVL_1},
		2: []types.PlayerSkillUpgradable{END_LVL_2},
		3: []types.PlayerSkillUpgradable{END_LVL_3},
		4: []types.PlayerSkillUpgradable{END_LVL_4},
		5: []types.PlayerSkillUpgradable{END_LVL_5},
		6: []types.PlayerSkillUpgradable{END_LVL_6},
		10: []types.PlayerSkillUpgradable{
			END_ULT_1,
			END_ULT_2,
		},
	},
	types.PathControl: {
		1: []types.PlayerSkillUpgradable{CON_LVL_1},
		2: []types.PlayerSkillUpgradable{CON_LVL_2},
		3: []types.PlayerSkillUpgradable{CON_LVL_3},
		4: []types.PlayerSkillUpgradable{CON_LVL_4},
		5: []types.PlayerSkillUpgradable{CON_LVL_5},
		6: []types.PlayerSkillUpgradable{CON_LVL_6},
		10: []types.PlayerSkillUpgradable{
			CON_ULT_1,
			CON_ULT_2,
		},
	},
	types.PathSpecial: {
		1: []types.PlayerSkillUpgradable{SPC_LVL_1},
		2: []types.PlayerSkillUpgradable{SPC_LVL_2},
		3: []types.PlayerSkillUpgradable{SPC_LVL_3},
		4: []types.PlayerSkillUpgradable{SPC_LVL_4},
		5: []types.PlayerSkillUpgradable{SPC_LVL_5},
		6: []types.PlayerSkillUpgradable{SPC_LVL_6},
		10: []types.PlayerSkillUpgradable{
			SPC_ULT_1,
			SPC_ULT_2,
		},
	},
}

// LVL to CD
var BaseCooldowns = map[int]int{
	1: 3,
	3: 4,
	4: 4,
	5: 4,
	6: 4,
}

type SkillDef struct {
	Name        string
	Description string
	Level       int
	Path        types.SkillPath
	Cost        int
	CD          int
	Trigger     types.Trigger
	Upgrades    []types.PlayerSkillUpgrade
	Events      map[types.CustomTrigger]func(owner types.PlayerEntity)
	Uuid        uuid.UUID

	CanUseFunc            func(types.PlayerEntity, types.FightInstance) bool
	ExecuteFunc           func(types.PlayerEntity, types.Entity, types.FightInstance, any) any
	UpgradableExecuteFunc func(ctx types.SkillContext) any
	CooldownFunc          func(int, int) int
	DerivedStatsFunc      func(int) []types.DerivedStat
	DescriptionFunc       func(int) string
	StatsFunc             func(int) map[types.Stat]int
	CostFunc              func(int) int
	TriggerFunc           func(int) types.Trigger
}

// CanUse implements [types.PlayerSkillUpgradable].
func (s SkillDef) CanUse(owner types.PlayerEntity, fightInstance types.FightInstance) bool {
	if s.CanUseFunc == nil {
		return true
	}

	return s.CanUseFunc(owner, fightInstance)
}

// Execute implements [types.PlayerSkillUpgradable].
func (s SkillDef) Execute(owner types.PlayerEntity, target types.Entity, fightInstance types.FightInstance, meta any) any {
	if s.ExecuteFunc == nil {
		return nil
	}

	return s.ExecuteFunc(owner, target, fightInstance, meta)
}

// GetCD implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetCD() int {
	if s.CD == 0 {
		return BaseCooldowns[s.GetLevel()]
	}

	if s.CD == -1 {
		return 0
	}

	return s.CD
}

// GetCooldown implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetCooldown(upgrades int) int {
	if s.CooldownFunc == nil {
		return s.GetCD()
	}

	return s.CooldownFunc(upgrades, s.GetCD())
}

// GetCost implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetCost() int {
	if s.Cost == 0 {
		return 1
	}

	if s.Cost == -1 {
		return 0
	}

	return s.Cost
}

// GetDerivedStats implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetDerivedStats(upgrades int) []types.DerivedStat {
	if s.DerivedStatsFunc == nil {
		return []types.DerivedStat{}
	}

	return s.DerivedStatsFunc(upgrades)
}

// GetDescription implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetDescription() string {
	return s.Description
}

// GetEvents implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetEvents() map[types.CustomTrigger]func(owner types.PlayerEntity) {
	return s.Events
}

// GetLevel implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetLevel() int {
	return s.Level
}

// GetName implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetName() string {
	return s.Name
}

// GetPath implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetPath() types.SkillPath {
	return s.Path
}

// GetStats implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetStats(upgrades int) map[types.Stat]int {
	if s.StatsFunc == nil {
		return make(map[types.Stat]int)
	}

	return s.StatsFunc(upgrades)
}

// GetTrigger implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetTrigger() types.Trigger {
	return s.Trigger
}

// GetUUID implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetUUID() uuid.UUID {
	return s.Uuid
}

// GetUpgradableCost implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetUpgradableCost(upgrades int) int {
	if s.CostFunc == nil {
		return s.GetCost()
	}

	return s.CostFunc(upgrades)
}

// GetUpgradableDescription implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetUpgradableDescription(upgrades int) string {
	if s.DescriptionFunc == nil {
		return s.Description
	}

	return s.DescriptionFunc(upgrades)
}

// GetUpgradableTrigger implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetUpgradableTrigger(upgrades int) types.Trigger {
	if s.TriggerFunc == nil {
		return s.Trigger
	}

	return s.TriggerFunc(upgrades)
}

// GetUpgrades implements [types.PlayerSkillUpgradable].
func (s SkillDef) GetUpgrades() []types.PlayerSkillUpgrade {
	return s.Upgrades
}

// IsLevelSkill implements [types.PlayerSkillUpgradable].
func (s SkillDef) IsLevelSkill() bool {
	return true
}

// UpgradableExecute implements [types.PlayerSkillUpgradable].
func (s SkillDef) UpgradableExecute(ctx types.SkillContext) any {
	if s.UpgradableExecuteFunc == nil {
		return s.Execute(ctx.Owner, ctx.Target, ctx.Fight, ctx.Meta)
	}

	return s.UpgradableExecuteFunc(ctx)
}

func HasUpgrade(upgrades, check int) bool {
	return upgrades&(1<<(check-1)) != 0
}

func FormatSkillMetaHeader(skill types.PlayerSkillUpgradable, upgrades int) string {
	trigger := skill.GetUpgradableTrigger(upgrades)
	if trigger.Type != types.TRIGGER_ACTIVE {
		return "[Pasywna]"
	}

	parts := make([]string, 0, 4)
	if types.HasFlag(trigger.Flags, types.FLAG_INSTANT_SKILL) {
		parts = append(parts, "Natychmiastowa")
	} else {
		parts = append(parts, "Aktywna")
	}

	cost := skill.GetUpgradableCost(upgrades)
	if cost <= 0 {
		parts = append(parts, "Koszt: 0 MP")
	} else {
		parts = append(parts, fmt.Sprintf("Koszt: %d MP", cost))
	}

	cd := skill.GetCooldown(upgrades)
	if cd <= 0 {
		parts = append(parts, "Brak CD")
	} else if cd == 1 {
		parts = append(parts, "CD: 1 tura")
	} else if cd >= 2 && cd <= 4 {
		parts = append(parts, fmt.Sprintf("CD: %d tury", cd))
	} else {
		parts = append(parts, fmt.Sprintf("CD: %d tur", cd))
	}

	if types.HasFlag(trigger.Flags, types.FLAG_IGNORE_CC) {
		parts = append(parts, "Działa pod CC")
	}

	return "[" + strings.Join(parts, " | ") + "]"
}

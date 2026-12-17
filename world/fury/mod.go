package fury

import (
	"sao/types"

	"github.com/google/uuid"
)

const (
	MaxTiers      = 5
	LevelsPerTier = 10
)

type Fury struct {
	ID               string
	Name             string
	Order            string
	Class            string
	Description      string
	Master           *uuid.UUID
	Tiers            []FuryTier
	CurrentTier      int
	SelectedVariants map[int]int
	Cooldowns        map[uuid.UUID]int
	BonusBurn        int
	XP               FuryXP
	LvlStats         func(lvl int, tier int) map[types.Stat]int
}

type FuryVariant struct {
	Name              string
	Description       string
	Stats             map[types.Stat]int
	Skills            []types.PlayerSkill
	BlocksBasicAttack bool
	SkillPowerMult    float64
}

type FuryTier struct {
	Tier          int
	Name          string
	Stats         map[types.Stat]int
	Skills        []types.PlayerSkill
	Variants      []FuryVariant
	RequiredItems map[string]int
}

type FuryXP struct {
	XP  int
	LVL int
}

func (f *Fury) MaxLevelForCurrentTier() int {
	tier := max(1, f.CurrentTier)
	return min(MaxTiers, tier) * LevelsPerTier
}

func (f *Fury) NextLvlXPGauge() int {
	return max(1, f.CurrentTier)*1000 + max(1, f.XP.LVL)*100
}

func (f *Fury) AddXP(xp int) {
	if xp <= 0 {
		return
	}
	maxLvl := f.MaxLevelForCurrentTier()
	if f.XP.LVL >= maxLvl {
		f.XP.XP = 0
		return
	}
	f.XP.XP += xp

	for f.XP.LVL < maxLvl && f.XP.XP >= f.NextLvlXPGauge() {
		f.XP.XP -= f.NextLvlXPGauge()
		f.XP.LVL++
	}

	if f.XP.LVL >= maxLvl {
		f.XP.XP = 0
	}
}

func (f *Fury) GetStats() map[types.Stat]int {
	baseStats := map[types.Stat]int{}
	if f.LvlStats != nil {
		baseStats = f.LvlStats(f.XP.LVL, f.CurrentTier)
	}

	limit := min(f.CurrentTier, len(f.Tiers))
	for i := range limit {
		tier := f.Tiers[i]
		for k, v := range tier.Stats {
			baseStats[k] += v
		}
		if len(tier.Variants) > 0 && f.SelectedVariants != nil {
			if idx, ok := f.SelectedVariants[tier.Tier]; ok && idx >= 0 && idx < len(tier.Variants) {
				for k, v := range tier.Variants[idx].Stats {
					baseStats[k] += v
				}
			}
		}
	}

	return baseStats
}

func (f *Fury) GetStat(stat types.Stat) int {
	if value, ok := f.GetStats()[stat]; ok {
		return value
	}
	return 0
}

func (f *Fury) GetSkills() []types.PlayerSkill {
	skills := make([]types.PlayerSkill, 0)
	limit := min(f.CurrentTier, len(f.Tiers))
	for i := range limit {
		tier := f.Tiers[i]
		skills = append(skills, tier.Skills...)
		if len(tier.Variants) > 0 && f.SelectedVariants != nil {
			if idx, ok := f.SelectedVariants[tier.Tier]; ok && idx >= 0 && idx < len(tier.Variants) {
				skills = append(skills, tier.Variants[idx].Skills...)
			}
		}
	}
	return skills
}

func (f *Fury) BlocksBasicAttack() bool {
	limit := min(f.CurrentTier, len(f.Tiers))
	for i := range limit {
		tier := f.Tiers[i]
		if len(tier.Variants) > 0 && f.SelectedVariants != nil {
			if idx, ok := f.SelectedVariants[tier.Tier]; ok && idx >= 0 && idx < len(tier.Variants) {
				if tier.Variants[idx].BlocksBasicAttack {
					return true
				}
			}
		}
	}
	return false
}

func (f *Fury) GetSkillPowerMult() float64 {
	mult := 1.0
	limit := min(f.CurrentTier, len(f.Tiers))
	for i := range limit {
		tier := f.Tiers[i]
		if len(tier.Variants) > 0 && f.SelectedVariants != nil {
			if idx, ok := f.SelectedVariants[tier.Tier]; ok && idx >= 0 && idx < len(tier.Variants) {
				if m := tier.Variants[idx].SkillPowerMult; m > 0 {
					mult *= m
				}
			}
		}
	}
	return mult
}

func (f *Fury) GetCooldown(id uuid.UUID) int {
	if f.Cooldowns == nil {
		return 0
	}
	return f.Cooldowns[id]
}

func (f *Fury) SetCooldown(id uuid.UUID, cd int) {
	if f.Cooldowns == nil {
		f.Cooldowns = make(map[uuid.UUID]int)
	}
	f.Cooldowns[id] = cd
}

func (f *Fury) ReduceCooldowns() {
	for id, cd := range f.Cooldowns {
		if cd > 0 {
			f.Cooldowns[id] = cd - 1
		}
	}
}

func (f *Fury) ResetFightState() {
	f.Cooldowns = make(map[uuid.UUID]int)
}

func (f *Fury) NextTier() *FuryTier {
	if f.CurrentTier >= MaxTiers || f.CurrentTier >= len(f.Tiers) {
		return nil
	}
	return &f.Tiers[f.CurrentTier]
}

func (f *Fury) NeedsVariantChoice() *FuryTier {
	if f.CurrentTier <= 0 || f.CurrentTier > len(f.Tiers) {
		return nil
	}
	tier := &f.Tiers[f.CurrentTier-1]
	if len(tier.Variants) == 0 {
		return nil
	}
	if f.SelectedVariants == nil {
		return tier
	}
	if _, ok := f.SelectedVariants[tier.Tier]; !ok {
		return tier
	}
	return nil
}

func (f *Fury) SelectVariant(tierNum int, idx int) bool {
	if tierNum <= 0 || tierNum > len(f.Tiers) {
		return false
	}
	tier := f.Tiers[tierNum-1]
	if idx < 0 || idx >= len(tier.Variants) {
		return false
	}
	if f.SelectedVariants == nil {
		f.SelectedVariants = make(map[int]int)
	}
	if _, already := f.SelectedVariants[tierNum]; already {
		return false
	}
	f.SelectedVariants[tierNum] = idx
	return true
}

func (f *Fury) Serialize() map[string]any {
	return map[string]any{
		"id":               f.ID,
		"name":             f.Name,
		"master":           f.Master,
		"currentTier":      f.CurrentTier,
		"selectedVariants": f.SelectedVariants,
		"bonusBurn":        f.BonusBurn,
		"xp":               f.XP,
	}
}

func Deserialize(data map[string]any) *Fury {
	id, _ := data["id"].(string)
	if id != "" {
		if tmpl, ok := NewFuryByID(id, nil); ok {
			if tier, ok := data["currentTier"].(int); ok && tier > 0 {
				tmpl.CurrentTier = tier
			}
			if xp, ok := data["xp"].(FuryXP); ok {
				tmpl.XP = xp
			}
			if vars, ok := data["selectedVariants"].(map[int]int); ok {
				tmpl.SelectedVariants = vars
			}
			if burn, ok := data["bonusBurn"].(int); ok {
				tmpl.BonusBurn = burn
			}
			return tmpl
		}
	}
	return &Fury{
		Name:             data["name"].(string),
		CurrentTier:      data["currentTier"].(int),
		XP:               data["xp"].(FuryXP),
		SelectedVariants: make(map[int]int),
	}
}

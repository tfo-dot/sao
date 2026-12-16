package inventory

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sao/types"
	"sao/utils"
	"strings"
	"sync"

	"github.com/google/uuid"
)

const CustomSkillPrefix = "SAO1:"

// CustomSkillBudgetForLevel returns the point budget available for a player's custom skills.
func CustomSkillBudgetForLevel(lvl int) int {
	if lvl < 1 {
		lvl = 1
	}
	return 10 + (lvl-1)*2
}

type SkillMechanic struct {
	Type  string `json:"type"`            // none | every_n | stacks | mana_scale | damage_bank | cd_on_break
	Param int    `json:"param,omitempty"` // N for every_n/stacks, % for damage_bank
}

type SkillAction struct {
	When       string `json:"when"`                 // on_cast | on_empowered | on_hit | on_got_hit | on_break | on_kill
	TargetSide string `json:"targetSide,omitempty"` // "" | ally | enemy (used for "dual" target mode)
	Type       string `json:"type"`                 // damage | heal | shield | stat_inc | stat_dec | stun | reduce_cd | restore_mana
	Stat       string `json:"stat,omitempty"`       // AD | AP | SPD | DEF | MR | AGL | ATK_VAMP | OMNI_VAMP
	Flat       int    `json:"flat,omitempty"`
	ADPct      int    `json:"adPct,omitempty"`
	APPct      int    `json:"apPct,omitempty"`
	HPPct      int    `json:"hpPct,omitempty"`
	Duration   int    `json:"duration,omitempty"`
	DmgType    int    `json:"dmgType,omitempty"` // 0=Physical, 1=Magical, 2=True
}

type CustomSkill struct {
	UUID        uuid.UUID     `json:"uuid"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	TargetMode  string        `json:"targetMode"` // enemy | ally | self | dual | all_enemies | all_allies
	CD          int           `json:"cd"`
	Cost        int           `json:"cost"`
	Instant     bool          `json:"instant,omitempty"`
	Mechanic    SkillMechanic `json:"mechanic"`
	Actions     []SkillAction `json:"actions"`
}

type customFightState struct {
	Uses       int
	Stacks     int
	ManaSpent  int
	BankedDmg  int
	ShieldDown bool
}

var (
	customStateMu sync.Mutex
	customStates  = make(map[string]*customFightState)
)

func getCustomFightState(fight types.FightInstance, ownerID, skillID uuid.UUID) *customFightState {
	key := fight.GetChannelId() + ":" + ownerID.String() + ":" + skillID.String()
	customStateMu.Lock()
	defer customStateMu.Unlock()
	st, ok := customStates[key]
	if !ok {
		st = &customFightState{ShieldDown: true}
		customStates[key] = st
	}
	return st
}

func ClearCustomSkillStates() {
	customStateMu.Lock()
	customStates = make(map[string]*customFightState)
	customStateMu.Unlock()
}

var validStats = map[string]types.Stat{
	"AD":        types.STAT_AD,
	"AP":        types.STAT_AP,
	"SPD":       types.STAT_SPD,
	"DEF":       types.STAT_DEF,
	"MR":        types.STAT_MR,
	"AGL":       types.STAT_AGL,
	"ATK_VAMP":  types.STAT_ATK_VAMP,
	"OMNI_VAMP": types.STAT_OMNI_VAMP,
}

func DecodeCustomSkill(code string) (*CustomSkill, error) {
	raw := strings.TrimSpace(code)
	raw = strings.TrimPrefix(raw, CustomSkillPrefix)
	if raw == "" {
		return nil, errors.New("pusty kod umiejętności")
	}

	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(raw)
		if err != nil {
			return nil, errors.New("nieprawidłowy format kodu (Base64)")
		}
	}

	var skill CustomSkill
	if err := json.Unmarshal(decoded, &skill); err != nil {
		return nil, errors.New("nieprawidłowe dane umiejętności (JSON)")
	}
	if skill.UUID == uuid.Nil {
		skill.UUID = uuid.New()
	}
	return &skill, nil
}

func EncodeCustomSkill(skill *CustomSkill) (string, error) {
	raw, err := json.Marshal(skill)
	if err != nil {
		return "", err
	}
	return CustomSkillPrefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

// PriceAndValidate validates a CustomSkill and computes its point cost server-side.
func PriceAndValidate(skill *CustomSkill, maxBudget int) (int, error) {
	if strings.TrimSpace(skill.Name) == "" || len(skill.Name) > 50 {
		return 0, errors.New("nazwa musi mieć od 1 do 50 znaków")
	}
	if len(skill.Description) > 300 {
		return 0, errors.New("opis może mieć maksymalnie 300 znaków")
	}
	if skill.CD < 0 || skill.CD > 15 {
		return 0, errors.New("CD musi być w zakresie 0–15")
	}
	if skill.Cost < 0 || skill.Cost > 10 {
		return 0, errors.New("koszt many musi być w zakresie 0–10")
	}
	if len(skill.Actions) == 0 || len(skill.Actions) > 6 {
		return 0, errors.New("umiejętność musi mieć od 1 do 6 akcji")
	}

	points := 0

	switch skill.TargetMode {
	case "self", "enemy", "ally":
		points += 0
	case "dual":
		points += 2
	case "all_enemies", "all_allies":
		points += 3
	default:
		return 0, fmt.Errorf("nieznany tryb celu: %s", skill.TargetMode)
	}

	if skill.Instant {
		points += 2
	}

	// Higher cooldown / mana cost refunds points; 0 CD costs extra.
	if skill.CD == 0 {
		points += 4
	} else if skill.CD > 3 {
		points -= min(4, skill.CD-3)
	}
	if skill.Cost == 0 {
		points += 2
	} else if skill.Cost > 1 {
		points -= min(4, (skill.Cost-1)*2)
	}

	switch skill.Mechanic.Type {
	case "", "none":
		skill.Mechanic.Type = "none"
	case "every_n", "stacks":
		if skill.Mechanic.Param < 2 || skill.Mechanic.Param > 5 {
			return 0, errors.New("parametr mechaniki every_n/stacks musi być w zakresie 2–5")
		}
		points += 1
	case "mana_scale":
		points += 2
	case "damage_bank":
		if skill.Mechanic.Param < 5 || skill.Mechanic.Param > 50 {
			return 0, errors.New("procent banku obrażeń musi być w zakresie 5–50")
		}
		points += 3
	case "cd_on_break":
		points -= 1
	default:
		return 0, fmt.Errorf("nieznana mechanika: %s", skill.Mechanic.Type)
	}

	for _, act := range skill.Actions {
		if act.Flat < 0 || act.ADPct < 0 || act.APPct < 0 || act.HPPct < 0 || act.Duration < 0 {
			return 0, errors.New("wartości akcji nie mogą być ujemne")
		}
		switch act.When {
		case "on_cast", "on_empowered", "on_hit", "on_got_hit", "on_break", "on_kill":
		default:
			return 0, fmt.Errorf("nieznany moment aktywacji: %s", act.When)
		}

		switch act.Type {
		case "damage":
			points += 2 + act.Flat/20 + (act.ADPct+act.APPct)/25 + act.HPPct/5
			if act.DmgType == int(types.DMG_TRUE) {
				points += 2
			}
		case "heal", "shield":
			points += 2 + act.Flat/20 + (act.ADPct+act.APPct)/25 + act.HPPct/5
		case "stat_inc", "stat_dec":
			if _, ok := validStats[act.Stat]; !ok {
				return 0, fmt.Errorf("nieznana statystyka: %s", act.Stat)
			}
			dur := max(1, act.Duration)
			points += 1 + act.Flat/10 + dur
		case "stun":
			points += 4 * max(1, act.Duration)
		case "reduce_cd":
			points += 3 * max(1, act.Flat)
		case "restore_mana":
			points += 3 * max(1, act.Flat)
		default:
			return 0, fmt.Errorf("nieznany typ akcji: %s", act.Type)
		}
	}

	if points < 1 {
		points = 1
	}
	if points > maxBudget {
		return points, fmt.Errorf("przekroczono budżet punktów (%d / %d pkt)", points, maxBudget)
	}
	return points, nil
}

func (c *CustomSkill) GetName() string        { return c.Name }
func (c *CustomSkill) GetDescription() string { return c.Description }
func (c *CustomSkill) GetUpgradableDescription(_ int) string {
	return c.Description
}
func (c *CustomSkill) GetUUID() uuid.UUID              { return c.UUID }
func (c *CustomSkill) GetCD() int                      { return c.CD }
func (c *CustomSkill) GetCooldown(_ int) int           { return c.CD }
func (c *CustomSkill) GetCost() int                    { return c.Cost }
func (c *CustomSkill) GetUpgradableCost(_ int) int     { return c.Cost }
func (c *CustomSkill) IsLevelSkill() bool              { return false }
func (c *CustomSkill) GetLevel() int                   { return 0 }
func (c *CustomSkill) GetPath() types.SkillPath        { return types.PathSpecial }
func (c *CustomSkill) GetUpgrades() []types.PlayerSkillUpgrade {
	return nil
}
func (c *CustomSkill) GetStats(_ int) map[types.Stat]int {
	return map[types.Stat]int{}
}
func (c *CustomSkill) GetDerivedStats(_ int) []types.DerivedStat {
	return nil
}
func (c *CustomSkill) GetEvents() map[types.CustomTrigger]func(owner types.PlayerEntity) {
	return nil
}
func (c *CustomSkill) CanUse(_ types.PlayerEntity, _ types.FightInstance) bool {
	return true
}

func (c *CustomSkill) GetTrigger() types.Trigger {
	flags := types.SkillFlag(0)
	if c.Instant {
		flags |= types.FLAG_INSTANT_SKILL
	}

	var target *types.TargetTrigger
	switch c.TargetMode {
	case "enemy":
		target = &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}
	case "ally":
		target = &types.TargetTrigger{Target: types.TARGET_SELF | types.TARGET_ALLY, MaxTargets: 1}
	case "dual":
		target = &types.TargetTrigger{Target: types.TARGET_SELF | types.TARGET_ALLY | types.TARGET_ENEMY, MaxTargets: 1}
	case "all_enemies":
		target = &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: -1}
	case "all_allies":
		target = &types.TargetTrigger{Target: types.TARGET_SELF | types.TARGET_ALLY, MaxTargets: -1}
	default:
		target = nil
	}

	return types.Trigger{
		Type:   types.TRIGGER_ACTIVE,
		Flags:  flags,
		Target: target,
	}
}

func (c *CustomSkill) GetUpgradableTrigger(_ int) types.Trigger {
	return c.GetTrigger()
}

func (c *CustomSkill) Execute(owner types.PlayerEntity, target types.Entity, fightInstance types.FightInstance, meta any) any {
	return c.UpgradableExecute(types.SkillContext{
		Owner:  owner,
		Target: target,
		Fight:  fightInstance,
		Meta:   meta,
	})
}

func (c *CustomSkill) UpgradableExecute(ctx types.SkillContext) any {
	st := getCustomFightState(ctx.Fight, ctx.Owner.GetUUID(), c.UUID)
	st.Uses++
	st.ManaSpent += c.Cost

	empowered := false
	switch c.Mechanic.Type {
	case "every_n":
		if c.Mechanic.Param > 0 && st.Uses%c.Mechanic.Param == 0 {
			empowered = true
		}
	case "stacks":
		st.Stacks++
		if c.Mechanic.Param > 0 && st.Stacks >= c.Mechanic.Param {
			empowered = true
			st.Stacks = 0
		}
	}

	target := ctx.Target
	if target == nil {
		target = ctx.Owner
	}

	targetIsEnemy := target.GetUUID() != ctx.Owner.GetUUID() && !isSameSide(ctx.Fight, ctx.Owner.GetUUID(), target.GetUUID())

	runActions := func(when string, actTarget types.Entity) {
		for _, act := range c.Actions {
			if act.When != when {
				continue
			}
			if c.TargetMode == "dual" && act.TargetSide != "" {
				if act.TargetSide == "enemy" && !targetIsEnemy {
					continue
				}
				if act.TargetSide == "ally" && targetIsEnemy {
					continue
				}
			}
			c.executeAction(ctx.Owner, actTarget, ctx.Fight, act, st)
		}
	}

	runActions("on_cast", target)
	if empowered {
		runActions("on_empowered", target)
	}

	if c.Mechanic.Type == "damage_bank" {
		pct := c.Mechanic.Param
		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:    c.Name + " (Bank)",
				Uuid:    uuid.New(),
				Trigger: types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_DAMAGE_GOT_HIT},
				ExecuteFunc: func(_ types.PlayerEntity, _ types.Entity, _ types.FightInstance, meta any) any {
					if dm, ok := meta.(types.DamageTriggerMeta); ok {
						for _, d := range dm.Effects {
							if !d.Percent {
								st.BankedDmg += utils.PercentOf(d.Value, pct)
							}
						}
					}
					return nil
				},
			},
			Expire: 1,
		})
	}

	c.registerReactiveHooks(ctx.Owner, target, ctx.Fight, st)
	return nil
}

func (c *CustomSkill) registerReactiveHooks(owner types.PlayerEntity, target types.Entity, fight types.FightInstance, st *customFightState) {
	hookEvents := map[string]types.SkillTrigger{
		"on_hit":     types.TRIGGER_ATTACK_HIT,
		"on_got_hit": types.TRIGGER_DAMAGE_GOT_HIT,
		"on_kill":    types.TRIGGER_ATTACK_HIT,
	}

	for when, trig := range hookEvents {
		hasAny := false
		for _, a := range c.Actions {
			if a.When == when {
				hasAny = true
				break
			}
		}
		if !hasAny {
			continue
		}

		w := when
		owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:    c.Name + " (" + w + ")",
				Uuid:    uuid.New(),
				Trigger: types.Trigger{Type: types.TRIGGER_PASSIVE, Event: trig},
				ExecuteFunc: func(o types.PlayerEntity, t types.Entity, fi types.FightInstance, _ any) any {
					if w == "on_kill" && (t == nil || t.GetCurrentHP() > 0) {
						return nil
					}
					actTarget := t
					if actTarget == nil {
						actTarget = target
					}
					for _, act := range c.Actions {
						if act.When == w {
							c.executeAction(o, actTarget, fi, act, st)
						}
					}
					return nil
				},
			},
			Expire:     1,
			AfterUsage: true,
		})
	}
}

func (c *CustomSkill) executeAction(owner types.PlayerEntity, target types.Entity, fight types.FightInstance, act SkillAction, st *customFightState) {
	val := act.Flat +
		utils.PercentOf(owner.GetStat(types.STAT_AD), act.ADPct) +
		utils.PercentOf(owner.GetStat(types.STAT_AP), act.APPct) +
		utils.PercentOf(owner.GetStat(types.STAT_HP), act.HPPct)

	if c.Mechanic.Type == "mana_scale" {
		val += 5 * st.ManaSpent
	}
	if c.Mechanic.Type == "damage_bank" && act.Type == "damage" && st.BankedDmg > 0 {
		val += st.BankedDmg
		st.BankedDmg = 0
	}

	dur := max(1, act.Duration)

	switch act.Type {
	case "damage":
		fight.HandleAction(types.Action{
			Event:  types.ACTION_DMG,
			Source: owner.GetUUID(),
			Target: target.GetUUID(),
			Meta: types.ActionDamage{
				Damage: []types.Damage{{Type: types.DamageType(act.DmgType), Value: val}},
			},
		})
	case "heal":
		fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: owner.GetUUID(),
			Target: target.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_HEAL, Value: val},
		})
	case "shield":
		var onExpire func(types.Entity, types.FightInstance, types.ActionEffect)
		hasBreak := false
		for _, a := range c.Actions {
			if a.When == "on_break" {
				hasBreak = true
				break
			}
		}
		if hasBreak || c.Mechanic.Type == "cd_on_break" {
			st.ShieldDown = false
			onExpire = func(e types.Entity, fi types.FightInstance, _ types.ActionEffect) {
				st.ShieldDown = true
				for _, a := range c.Actions {
					if a.When == "on_break" {
						c.executeAction(owner, target, fi, a, st)
					}
				}
			}
		}
		fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: owner.GetUUID(),
			Target: target.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_SHIELD, Value: val, Duration: dur, OnExpire: onExpire},
		})
	case "stat_inc":
		if stat, ok := validStats[act.Stat]; ok {
			fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: owner.GetUUID(),
				Target: target.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_STAT_INC,
					Value:    val,
					Duration: dur,
					Meta:     types.ActionEffectStat{Stat: stat},
				},
			})
		}
	case "stat_dec":
		if stat, ok := validStats[act.Stat]; ok {
			fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: owner.GetUUID(),
				Target: target.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_STAT_DEC,
					Value:    val,
					Duration: dur,
					Meta:     types.ActionEffectStat{Stat: stat},
				},
			})
		}
	case "stun":
		fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: owner.GetUUID(),
			Target: target.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_STUN, Duration: dur},
		})
	case "reduce_cd":
		for range max(1, act.Flat) {
			owner.ReduceCooldowns(types.TRIGGER_TURN)
		}
	case "restore_mana":
		owner.RestoreMana(max(1, act.Flat))
	}
}

func isSameSide(fight types.FightInstance, a, b uuid.UUID) bool {
	for _, ally := range fight.GetAlliesFor(a) {
		if ally.GetUUID() == b {
			return true
		}
	}
	return a == b
}

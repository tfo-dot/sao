package inventory

import (
	"fmt"
	"sao/types"
	"sao/utils"

	"github.com/google/uuid"
)

var DMG_LVL_1 = SkillDef{
	Name:        "Poziom 1 - obrażenia",
	Path:        types.PathDamage,
	Level:       1,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Flags: types.FLAG_INSTANT_SKILL},
	Description: "Zwiększa obrażenia kolejnego ataku o 10 na jedną turę",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Damage", Description: "Wartość zwiększenia wynosi 20 + 1% AD + 1% AP"},
		{Id: "Duration", Description: "Zwiększa czas trwania o 1 turę"},
	},
	DescriptionFunc: func(upgrades int) string {
		upgradeSegment := []string{"10", "1 turę"}
		if HasUpgrade(upgrades, 2) {
			upgradeSegment[0] = "20 + 1% AD + 1% AP"
		}
		if HasUpgrade(upgrades, 3) {
			upgradeSegment[1] = "2 tury"
		}
		return fmt.Sprintf("Zwiększa obrażenia kolejnego ataku o %s na %s.", upgradeSegment[0], upgradeSegment[1])
	},
	CooldownFunc: func(upgrades int, base int) int {
		if HasUpgrade(upgrades, 1) {
			return base - 1
		}
		return base
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		baseIncrease := 10
		baseDuration := 1

		if ctx.HasUpgrade(2) {
			baseIncrease = 20
			baseIncrease += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AD), 1)
			baseIncrease += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 1)
		}

		if ctx.HasUpgrade(3) {
			baseDuration++
		}

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Obrażenia 1 - Efekt",
				Description: "Zwiększa obrażenia kolejnego ataku o 10 na 1 turę",
				Uuid:        uuid.New(),
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
				ExecuteFunc: func(_ types.PlayerEntity, _ types.Entity, _ types.FightInstance, _ any) any {
					return types.AttackTriggerMeta{Effects: []types.DamagePartial{{Value: baseIncrease, Type: 0}}}
				},
			},
			Expire: baseDuration,
		})

		return nil
	},
}

var DMG_LVL_2 = SkillDef{
	Name:        "Poziom 2 - obrażenia",
	Path:        types.PathDamage,
	Level:       2,
	Cost:        -1,
	CD:          -1,
	Trigger:     types.Trigger{Type: types.TRIGGER_TYPE_NONE},
	Description: "Zwiększa otrzymywany atak co poziom o 5",
	Events: map[types.CustomTrigger]func(owner types.PlayerEntity){
		types.CUSTOM_TRIGGER_UNLOCK: func(owner types.PlayerEntity) {
			owner.SetLevelStat(types.STAT_AD, owner.GetLevelStat(types.STAT_AD)+5)
		},
	},
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "APPen", Description: "Otrzymujesz 1% AP jako przebicie magiczne"},
		{Id: "APStat", Description: "Otrzymujesz 10% AD jako AP"},
		{Id: "ADPen", Description: "Otrzymujesz 1% AD jako przebicie pancerza"},
	},
	DescriptionFunc: func(upgrades int) string {
		upgradeSegments := []string{"", "", ""}
		if HasUpgrade(upgrades, 1) {
			upgradeSegments[0] = "\nOtrzymujesz 1% AP jako przebicie magiczne."
		}
		if HasUpgrade(upgrades, 2) {
			upgradeSegments[1] = "\nOtrzymujesz 10% AD jako AP"
		}
		if HasUpgrade(upgrades, 3) {
			upgradeSegments[2] = "\nOtrzymujesz 1% AD jako przebicie pancerza"
		}
		return "Zwiększa otrzymywany atak co poziom o 5." + upgradeSegments[0] + upgradeSegments[1] + upgradeSegments[2]
	},
	DerivedStatsFunc: func(upgrades int) []types.DerivedStat {
		statList := make([]types.DerivedStat, 0)
		if HasUpgrade(upgrades, 1) {
			statList = append(statList, types.DerivedStat{Base: types.STAT_AP, Derived: types.STAT_MAGIC_PEN, Percent: 1})
		}
		if HasUpgrade(upgrades, 2) {
			statList = append(statList, types.DerivedStat{Base: types.STAT_AD, Derived: types.STAT_AP, Percent: 10})
		}
		if HasUpgrade(upgrades, 3) {
			statList = append(statList, types.DerivedStat{Base: types.STAT_AD, Derived: types.STAT_LETHAL, Percent: 1})
		}
		return statList
	},
}

var DMG_LVL_3 = SkillDef{
	Name:        "Poziom 3 - obrażenia",
	Path:        types.PathDamage,
	Level:       3,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Flags: types.FLAG_INSTANT_SKILL},
	Description: "Kolejny atak zada dodatkowe 25 obrażeń",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Damage", Description: "Wartość zwiększenia wynosi 30 + 2% AD + 2% AP"},
		{Id: "Ripple", Description: "Zadaje dodatkowe 25+20% AP obrażeń wszystkim wrogom (poza celem ataku)"},
		{Id: "Isolate", Description: "Zadaje dodatkowe 25% obrażeń gdy jesteś w walce z jednym (żywym) przeciwnikiem"},
	},
	DescriptionFunc: func(upgrades int) string {
		segments := []string{"25", "", ""}
		if HasUpgrade(upgrades, 1) {
			segments[0] = "30 + 2% AD + 2% AP"
		}
		if HasUpgrade(upgrades, 2) {
			segments[1] = " Zadaje wszystkim wrogom (poza celem ataku) 25+20% AP obrażeń."
		}
		if HasUpgrade(upgrades, 3) {
			segments[2] = " Zadaje dodatkowe 25% obrażeń gdy jesteś w walce z jednym (żywym) przeciwnikiem"
		}
		return fmt.Sprintf("Kolejny atak zada dodatkowe %s obrażeń.%s %s", segments[0], segments[2], segments[1])
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		baseDamage := 25
		if ctx.HasUpgrade(1) {
			baseDamage = 30
			baseDamage += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AD), 2)
			baseDamage += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 2)
		}

		if ctx.HasUpgrade(3) && len(ctx.Fight.GetAlliesFor(ctx.Target.GetUUID())) == 0 {
			baseDamage += utils.PercentOf(baseDamage, 125)
		}

		ripple := ctx.HasUpgrade(2)

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Obrażenia 3 - Efekt",
				Description: "Kolejny atak zada dodatkowe 25 obrażeń",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
				ExecuteFunc: func(owner types.PlayerEntity, target types.Entity, _ types.FightInstance, _ any) any {
					if ripple {
						origUUID := target.GetUUID()
						owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
							Value: types.SimpleSkill{
								Name:        "Obrażenia 3 - Efekt 2",
								Description: "Zadaje 25 obrażeń wszystkim wrogom (poza celem ataku)",
								Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_HIT},
								ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
									dmgValue := 25 + utils.PercentOf(owner.GetStat(types.STAT_AP), 20)
									for _, entity := range fight.GetAlliesFor(origUUID) {
										fight.HandleAction(types.Action{
											Event:  types.ACTION_DMG,
											Source: owner.GetUUID(),
											Target: entity.GetUUID(),
											Meta:   types.ActionDamage{Damage: []types.Damage{{Value: dmgValue}}},
										})
									}
									return nil
								},
							},
							Expire: 1,
						})
					}
					return types.AttackTriggerMeta{Effects: []types.DamagePartial{{Value: baseDamage}}}
				},
			},
			AfterUsage: true,
			Expire:     1,
		})

		return nil
	},
}

var DMG_LVL_4 = SkillDef{
	Name:        "Poziom 4 - obrażenia",
	Path:        types.PathDamage,
	Level:       4,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Flags: types.FLAG_INSTANT_SKILL},
	Description: "Zwiększa zasoby (doświadczenie i złoto) o 10% po zabiciu przeciwnika",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Increase", Description: "Wartość zwiększenia wynosi 20."},
		{Id: "PartyWide", Description: "Efekt zwiększenia zasobów działa na całą drużynę"},
		{Id: "ManaReturn", Description: "Zabicie przywróci punkt many"},
	},
	DescriptionFunc: func(upgrades int) string {
		segments := []string{"10%", "", ""}
		if HasUpgrade(upgrades, 1) {
			segments[0] = "20%"
		}
		if HasUpgrade(upgrades, 2) {
			segments[1] = " Efekt zwiększenia zasobów działa na całą drużynę,"
		}
		if HasUpgrade(upgrades, 3) {
			segments[2] = " Dodatkowo przy aktywacji przywróci tobie punkt many,"
		}
		return fmt.Sprintf(
			"Kolejny zabity przeciwnik (w ciągu tury) da zwiększone zasoby (doświadczenie i złoto) o %s.%s%s",
			segments[0], segments[2], segments[1],
		)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		increaseValue := 10
		if ctx.HasUpgrade(1) {
			increaseValue = 20
		}
		manaReturn := ctx.HasUpgrade(3)

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Obrażenia 4 - Efekt",
				Description: "Kolejny zabity wróg (w ciągu tury) da 10% więcej zasobów",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_HIT},
				ExecuteFunc: func(owner types.PlayerEntity, target types.Entity, fight types.FightInstance, _ any) any {
					if target.GetCurrentHP() <= 0 {
						fight.HandleAction(types.Action{
							Event:  types.ACTION_EFFECT,
							Target: target.GetUUID(),
							Source: owner.GetUUID(),
							Meta:   types.ActionEffect{Effect: types.EFFECT_LOOT_INCREASE, Value: increaseValue},
						})

						if manaReturn {
							owner.RestoreMana(1)
						}
					}
					return nil
				},
			},
			AfterUsage: true,
			Expire:     1,
		})

		return nil
	},
}

var DMG_LVL_5 = SkillDef{
	Name:        "Poziom 5 - obrażenia",
	Path:        types.PathDamage,
	Level:       5,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 3}},
	Description: "Zadaje 3 wrogom 100 + 40% AD + 30% AP",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "DamageRat", Description: "Obrażenia wynoszą 100 + 50% AD + 40% AP"},
		{Id: "MaxCount", Description: "Maksymalna ilość celów wynosi 6"},
		{Id: "DamageHP", Description: "Obrażenia umiejętności są zwiększone o 25% jeśli cel ma więcej niż 70% HP"},
	},
	TriggerFunc: func(upgrades int) types.Trigger {
		maxTargets := 3
		if HasUpgrade(upgrades, 2) {
			maxTargets = 6
		}
		return types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: maxTargets}}
	},
	DescriptionFunc: func(upgrades int) string {
		upgradeSegments := []string{"40% AD + 30% AP", ""}
		if HasUpgrade(upgrades, 1) {
			upgradeSegments[0] = "50% AD + 40% AP"
		}

		targetCount := 3
		if HasUpgrade(upgrades, 2) {
			targetCount = 6
		}

		if HasUpgrade(upgrades, 3) {
			upgradeSegments[1] = " Obrażenia (celu) są zwiększone o 25% jeśli cel ma więcej niż 70% HP."
		}

		return fmt.Sprintf("Zadaje %d wrogom 100 + %s.%s", targetCount, upgradeSegments[0], upgradeSegments[1])
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		baseDamage := 100
		baseDamage += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AD), 40)
		baseDamage += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 30)

		if ctx.HasUpgrade(1) {
			baseDamage += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AD), 10)
			baseDamage += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 10)
		}

		maxHPThreshold := utils.PercentOf(ctx.Target.GetStat(types.STAT_HP), 70)
		if ctx.HasUpgrade(3) && ctx.Target.GetCurrentHP() > maxHPThreshold {
			baseDamage = utils.PercentOf(baseDamage, 125)
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_DMG,
			Source: ctx.Owner.GetUUID(),
			Target: ctx.Target.GetUUID(),
			Meta:   types.ActionDamage{Damage: []types.Damage{{Value: baseDamage}}},
		})

		return nil
	},
}

var DMG_LVL_6 = SkillDef{
	Name:        "Poziom 6 - obrażenia",
	Path:        types.PathDamage,
	Level:       6,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
	Description: "Oznacza wroga, uderzenie zada mu 5% aktualnego HP",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "DmgIncrease", Description: "Obrażenia zwiększone o 5%"},
		{Id: "Execute", Description: "Gdy zdrowie celu po rozbiciu spadnie poniżej 10% AD użytkownika dobije go."},
	},
	DescriptionFunc: func(upgrades int) string {
		dmgFactor := 5
		if HasUpgrade(upgrades, 1) {
			dmgFactor = 10
		}

		executeUpgrade := ""
		if HasUpgrade(upgrades, 2) {
			executeUpgrade = " Gdy zdrowie celu po rozbiciu spadnie poniżej 10% AD użytkownika dobije go."
		}

		return fmt.Sprintf("Oznacza wroga, uderzenie zada mu %d%%.%s", dmgFactor, executeUpgrade)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		dmgFactor := 5
		if ctx.HasUpgrade(1) {
			dmgFactor += 5
		}

		ownerUUID := ctx.Owner.GetUUID()
		executeUpgrade := ctx.HasUpgrade(2)

		ctx.Target.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Efekt obrażenia - poziom 6",
				Description: "Zadaje obrażenia równe 5% maksymalnego HP celu",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_GOT_HIT},
				ExecuteFunc: func(_ types.PlayerEntity, target types.Entity, fightInstance types.FightInstance, _ any) any {
					if target.GetUUID() != ownerUUID {
						return nil
					}

					og := fightInstance.GetEntity(ownerUUID)

					fightInstance.HandleAction(types.Action{
						Event:  types.ACTION_DMG,
						Target: ownerUUID,
						Source: ownerUUID,
						Meta: types.ActionDamage{
							Damage: []types.Damage{{Value: utils.PercentOf(target.GetCurrentHP(), dmgFactor), Type: 0}},
						},
					})

					if executeUpgrade {
						execThreshold := utils.PercentOf(og.GetStat(types.STAT_AD), 10)
						if target.GetCurrentHP() < execThreshold {
							fightInstance.HandleAction(types.Action{
								Event:  types.ACTION_DMG,
								Target: ownerUUID,
								Source: ownerUUID,
								Meta:   types.ActionDamage{Damage: []types.Damage{{Value: target.GetCurrentHP() + 1, Type: types.DMG_TRUE}}},
							})
						}
					}

					return nil
				},
			},
			Expire: 1,
		})

		return nil
	},
}

var DMG_ULT_1 = SkillDef{
	Name:        "Poziom 10 - obrażenia",
	Path:        types.PathDamage,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Na 2 tury prowokuje wszystkich wrogów niwelując wszystkie otrzymane obrażenia. Po zakończeniu prowokacji leczy się całkowicie, zyskując jedną turę odporności na efekty kontroli tłumu, a wszyscy wrogowie zostają ogłuszeni. Następnie przez 8 tur zyskuje 10% kradzieży życia oraz tarczę równą 50% przyjętych obrażeń. Jego AD i AP jest zwiększone o 120% i dodatkowo o 1% przyjętych obrażeń.",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ctx.Owner.SetLevelSkillMeta(10, 0)

		handlerUuid := ctx.Fight.AppendEventHandler(
			ctx.Owner.GetUUID(),
			types.TRIGGER_DAMAGE_GOT_HIT,
			func(_, target types.Entity, _ types.FightInstance, meta any) any {
				for _, event := range meta.(types.DamageTriggerMeta).Effects {
					if event.Percent {
						continue
					}

					prev := 0
					if raw := target.(types.PlayerEntity).GetLevelSkillMeta(10); raw != nil {
						prev = raw.(int)
					}
					target.(types.PlayerEntity).SetLevelSkillMeta(10, prev+event.Value)
				}

				return nil
			},
		)

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Owner.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect: types.EFFECT_RESIST, Duration: 2, Meta: types.ActionEffectResist{All: true, DmgType: 4},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Owner.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_TAUNT,
				Duration: 2,
				OnExpire: func(owner types.Entity, fight types.FightInstance, _ types.ActionEffect) {
					owner.Heal(owner.GetStat(types.STAT_HP))
					fight.RemoveEventHandler(handlerUuid)

					dmgTaken := 0
					if raw := owner.(types.PlayerEntity).GetLevelSkillMeta(10); raw != nil {
						dmgTaken = raw.(int)
					}

					for _, entity := range fight.GetEnemiesFor(owner.GetUUID()) {
						fight.HandleAction(types.Action{
							Event:  types.ACTION_EFFECT,
							Target: entity.GetUUID(),
							Source: owner.GetUUID(),
							Meta:   types.ActionEffect{Effect: types.EFFECT_STUN, Duration: 1},
						})
					}

					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    10,
							Duration: 8,
							Meta:     types.ActionEffectStat{Stat: types.STAT_ATK_VAMP, IsPercent: false},
						},
					})

					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect: types.EFFECT_SHIELD, Value: utils.PercentOf(dmgTaken, 50), Duration: 8,
						},
					})

					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    utils.PercentOf(dmgTaken, 1),
							Duration: 8,
							Meta:     types.ActionEffectStat{Stat: types.STAT_AD},
						},
					})

					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    utils.PercentOf(dmgTaken, 1),
							Duration: 8,
							Meta:     types.ActionEffectStat{Stat: types.STAT_AP},
						},
					})

					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    20,
							Duration: 8,
							Meta:     types.ActionEffectStat{Stat: types.STAT_AD, IsPercent: true},
						},
					})

					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    20,
							Duration: 8,
							Meta:     types.ActionEffectStat{Stat: types.STAT_AP, IsPercent: true},
						},
					})
				},
			},
		})

		return nil
	},
}

var DMG_ULT_2 = SkillDef{
	Name:        "Poziom 10 - obrażenia",
	Path:        types.PathDamage,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Zwiększa swoje AD i AP o 25% na 10 tur. Ataki i umiejętności zyskują 10% kradzieży życia. Każdy atak pali wrogów zadając obrażenia w wysokości 100 + (20% AP * tura efektu). Zabicie przeciwnika przedłuża ten efekt o jedną turę.",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    25,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_AD, IsPercent: true},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    25,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_AP, IsPercent: true},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    10,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_ATK_VAMP},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    10,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_OMNI_VAMP},
			},
		})

		var effectUuid uuid.UUID
		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Obrażenia 1 - Efekt",
				Description: "Zwiększa obrażenia kolejnego ataku o 10 na 1 turę",
				Uuid:        uuid.New(),
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
				ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, _ types.FightInstance, _ any) any {
					return types.AttackTriggerMeta{Effects: []types.DamagePartial{{
						Value: 100 + utils.PercentOf(owner.GetStat(types.STAT_AP), 20)*owner.GetEffectByUUID(effectUuid).Duration,
					}}}
				},
			},
			AfterUsage: false,
			Expire:     10,
		})

		return nil
	},
}

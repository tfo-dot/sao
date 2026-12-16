package inventory

import (
	"fmt"
	"sao/types"
	"sao/utils"

	"github.com/google/uuid"
)

var END_LVL_1 = SkillDef{
	Name:        "Poziom 1 - wytrzymałość",
	Path:        types.PathEndurance,
	Level:       1,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Otrzymujesz tarczę o wartości 10 na jedną turę",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Damage", Description: "Zwiększa wartość tarczy do 20 + 3%HP + 2%ATK"},
		{Id: "Duration", Description: "Zwiększa czas trwania o 1 turę"},
	},
	DescriptionFunc: func(upgrades int) string {
		baseIncrease := "10"
		baseDuration := 1

		if HasUpgrade(upgrades, 1) {
			baseIncrease = "20 + 3%HP + 2%ATK"
		}

		if HasUpgrade(upgrades, 2) {
			baseDuration = 2
		}

		return fmt.Sprintf("Otrzymujesz tarczę o wartości %s na %d tur", baseIncrease, baseDuration)
	},
	CooldownFunc: func(upgrades int, base int) int {
		if HasUpgrade(upgrades, 1) {
			return base - 1
		}
		return base
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		baseIncrease := 10
		baseDuration := 2

		if ctx.HasUpgrade(1) {
			baseIncrease = 20
			baseIncrease += utils.PercentOf(ctx.Owner.GetStat(types.STAT_HP), 3)
			baseIncrease += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AD), 2)
		}

		if ctx.HasUpgrade(2) {
			baseDuration++
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Owner.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_SHIELD, Value: baseIncrease, Duration: baseDuration},
		})

		return nil
	},
}

var END_LVL_2 = SkillDef{
	Name:        "Poziom 2 - wytrzymałość",
	Path:        types.PathEndurance,
	Level:       2,
	Cost:        -1,
	CD:          -1,
	Trigger:     types.Trigger{Type: types.TRIGGER_TYPE_NONE},
	Description: "Zwiększa zdrowie zyskiwane co poziom o 5",
	Events: map[types.CustomTrigger]func(owner types.PlayerEntity){
		types.CUSTOM_TRIGGER_UNLOCK: func(owner types.PlayerEntity) {
			owner.SetLevelStat(types.STAT_HP, owner.GetLevelStat(types.STAT_HP)+5)
		},
	},
	Upgrades: []types.PlayerSkillUpgrade{
		{
			Id: "Increase",
			Events: map[types.CustomTrigger]func(owner types.PlayerEntity){
				types.CUSTOM_TRIGGER_UNLOCK: func(owner types.PlayerEntity) {
					owner.SetLevelStat(types.STAT_HP, owner.GetLevelStat(types.STAT_HP)+5)
				},
			},
			Description: "Zwiększa zdrowie otrzymywane co poziom o dodatkowe 5 (łączenie 10)",
		},
		{Id: "DEFIncrease", Description: "Otrzymujesz 1% dodatkowego HP jako pancerz"},
		{Id: "RESIncrease", Description: "Otrzymujesz 1% dodatkowego HP jako odporność na magię"},
	},
	DescriptionFunc: func(upgrades int) string {
		baseIncrease := 5
		if HasUpgrade(upgrades, 1) {
			baseIncrease = 10
		}

		defUpgrade := ""
		if HasUpgrade(upgrades, 2) {
			defUpgrade = "\nOtrzymujesz pancerz równy 1% dodatkowego HP."
		}

		mrUpgrade := ""
		if HasUpgrade(upgrades, 3) {
			mrUpgrade = "\nOtrzymujesz odporność na magię równą 1% dodatkowego HP."
		}

		return fmt.Sprintf("Zwiększa zdrowie zyskiwane co poziom o %d.%s%s", baseIncrease, defUpgrade, mrUpgrade)
	},
	DerivedStatsFunc: func(upgrades int) []types.DerivedStat {
		statList := make([]types.DerivedStat, 0)

		if HasUpgrade(upgrades, 2) {
			statList = append(statList, types.DerivedStat{Base: types.STAT_HP_PLUS, Derived: types.STAT_DEF, Percent: 1})
		}

		if HasUpgrade(upgrades, 3) {
			statList = append(statList, types.DerivedStat{Base: types.STAT_HP_PLUS, Derived: types.STAT_MR, Percent: 1})
		}

		return statList
	},
}

var END_LVL_3 = SkillDef{
	Name:        "Poziom 3 - wytrzymałość",
	Path:        types.PathEndurance,
	Level:       3,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
	Description: "Oznacza cel na turę, atak rozbije oznaczenie i wyleczy o 5% maksymalnego HP celu",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Ally", Description: "Sojusznik może rozbić oznaczenie"},
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Increase", Description: "Zwiększa leczenie o dodatkowe 5%"},
	},
	DescriptionFunc: func(upgrades int) string {
		baseHeal := 5
		if HasUpgrade(upgrades, 3) {
			baseHeal = 10
		}

		allyUpgrade := ""
		if HasUpgrade(upgrades, 1) {
			allyUpgrade = " (także sojusznika)"
		}

		return fmt.Sprintf("Oznacza cel na turę, kolejny atak%s rozbije oznaczenie i wyleczy o %d%%HP", allyUpgrade, baseHeal)
	},
	CooldownFunc: func(upgrades int, base int) int {
		if HasUpgrade(upgrades, 2) {
			return base - 1
		}
		return base
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		healFactor := 5
		if ctx.HasUpgrade(3) {
			healFactor += 5
		}

		ownerUUID := ctx.Owner.GetUUID()
		onlyOwner := ctx.HasUpgrade(1)

		ctx.Target.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Efekt wytrzymałości - poziom 3",
				Description: "Leczy o 5% maksymalnego HP celu",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_GOT_HIT},
				ExecuteFunc: func(_ types.PlayerEntity, target types.Entity, fightInstance types.FightInstance, _ any) any {
					if target.GetUUID() != ownerUUID && !onlyOwner {
						return nil
					}

					og := fightInstance.GetEntity(ownerUUID)

					fightInstance.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Target: ownerUUID,
						Source: ownerUUID,
						Meta: types.ActionEffect{
							Effect: types.EFFECT_HEAL,
							Value:  utils.PercentOf(og.GetStat(types.STAT_HP), healFactor),
						},
					})

					return nil
				},
			},
			Expire: 1,
		})

		return nil
	},
}

var END_LVL_4 = SkillDef{
	Name:        "Poziom 4 - wytrzymałość",
	Path:        types.PathEndurance,
	Level:       4,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Zmniejszy obrażenia kolejnego otrzymanego ataku o 20%",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Reduce", Description: "Redukcja obrażeń zwiększona do 25%"},
		{Id: "Duration", Description: "Efekt działa przez całą ture"},
		{Id: "Type", Description: "Efekt działa na wszystkie obrażenia (wcześniej tylko ataki)"},
	},
	DescriptionFunc: func(upgrades int) string {
		baseReduce := "20%"
		if HasUpgrade(upgrades, 1) {
			baseReduce = "25%"
		}

		baseDuration := "kolejny"
		if HasUpgrade(upgrades, 2) {
			baseDuration = "wszystkie"
		}

		baseEvent := "otrzymany atak"
		if HasUpgrade(upgrades, 3) {
			if HasUpgrade(upgrades, 2) {
				baseDuration = "kolejne"
			}
			baseEvent = "otrzymane obrażenia"
		}

		return fmt.Sprintf("Przez jedną turę zmniejsza %s %s o %s", baseDuration, baseEvent, baseReduce)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		baseReduce := 20
		if ctx.HasUpgrade(1) {
			baseReduce += 5
		}

		baseEvent := types.TRIGGER_ATTACK_GOT_HIT
		if ctx.HasUpgrade(3) {
			baseEvent = types.TRIGGER_DAMAGE
		}

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Efekt wytrzymałości - poziom 4",
				Description: "Zmniejszy obrażenia kolejnego otrzymanego ataku o 20%",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: baseEvent},
				ExecuteFunc: func(_ types.PlayerEntity, _ types.Entity, _ types.FightInstance, meta any) any {
					if baseEvent == types.TRIGGER_ATTACK_GOT_HIT {
						tempMeta := meta.(types.AttackTriggerMeta)
						for idx, dmg := range tempMeta.Effects {
							tempMeta.Effects[idx].Value = -utils.PercentOf(dmg.Value, baseReduce)
						}
						return tempMeta
					}

					tempMeta := meta.(types.DamageTriggerMeta)
					for idx, dmg := range tempMeta.Effects {
						tempMeta.Effects[idx].Value = -utils.PercentOf(dmg.Value, baseReduce)
					}
					return tempMeta
				},
			},
			AfterUsage: true,
			Expire:     1,
			Either:     ctx.HasUpgrade(3),
		})

		return nil
	},
}

var END_LVL_5 = SkillDef{
	Name:        "Poziom 5 - wytrzymałość",
	Path:        types.PathEndurance,
	Level:       5,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Otrzymujesz 25 tarczy za każdego (żywego) przeciwnika w walce i prowokujesz ich wszystkich",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Duration", Description: "Tarcza i prowokacja działają turę dłużej"},
		{Id: "Increase", Description: "Zwiększa wartość tarczy o 2% HP + 20% AP"},
		{Id: "Heal", Description: "Po wygaśnięciu tarczy leczy o 50% pozostałej wartości"},
	},
	DescriptionFunc: func(upgrades int) string {
		baseShield := "25"
		if HasUpgrade(upgrades, 2) {
			baseShield = "25 + 2% HP + 10% AP"
		}

		duration := "1"
		if HasUpgrade(upgrades, 1) {
			duration = "2"
		}

		heal := ""
		if HasUpgrade(upgrades, 3) {
			heal = " Po wygaśnięciu tarczy leczysz się o 50% pozostałej wartości"
		}

		return fmt.Sprintf("Otrzymujesz %s tarczy za każdego przeciwnika prowokując wszystkich wrogów. Tarcza i prowokacja działają przez %s tur.%s", baseShield, duration, heal)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		enemiesCount := len(ctx.Fight.GetEnemiesFor(ctx.Owner.GetUUID()))

		baseShield := 25
		if ctx.HasUpgrade(2) {
			baseShield += utils.PercentOf(ctx.Owner.GetStat(types.STAT_HP), 2)
			baseShield += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 20)
		}

		duration := 1
		if ctx.HasUpgrade(1) {
			duration++
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Owner.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_SHIELD,
				Value:    enemiesCount * baseShield,
				Duration: duration,
				OnExpire: func(owner types.Entity, fight types.FightInstance, meta types.ActionEffect) {
					if HasUpgrade(owner.(types.PlayerEntity).GetUpgrades(5), 3) && meta.Value > 0 {
						healValue := utils.PercentOf(meta.Value, 50)
						fight.HandleAction(types.Action{
							Event:  types.ACTION_EFFECT,
							Source: owner.GetUUID(),
							Meta:   types.ActionEffect{Effect: types.EFFECT_HEAL, Value: healValue},
						})
					}
				},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_TAUNT, Duration: duration},
		})

		return nil
	},
}

var END_LVL_6 = SkillDef{
	Name:        "Poziom 6 - wytrzymałość",
	Path:        types.PathEndurance,
	Level:       6,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Zmniejsza wszystkie obrażenia otrzymywane przez sojuszników i niego samego o 10%, przez jedną turę",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Cost", Description: "Umiejętność nie kosztuje many"},
		{Id: "Increase", Description: "Zwiększa redukcję obrażeń do 15%"},
	},
	DescriptionFunc: func(upgrades int) string {
		baseReduce := 10
		if HasUpgrade(upgrades, 2) {
			baseReduce = 15
		}
		return fmt.Sprintf("Zmniejsza wszystkie obrażenia otrzymywane przez sojuszników i niego samego o %d przez jedną turę.", baseReduce)
	},
	CostFunc: func(upgrades int) int {
		if HasUpgrade(upgrades, 1) {
			return 0
		}
		return 1
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		baseReduce := 10
		if ctx.HasUpgrade(2) {
			baseReduce = 15
		}

		targets := ctx.Fight.GetAlliesFor(ctx.Owner.GetUUID())
		for _, target := range targets {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: target.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_RESIST,
					Value:    baseReduce,
					Duration: 1,
					Meta:     types.ActionEffectResist{IsPercent: true, DmgType: 4},
				},
			})
		}

		return nil
	},
}

var END_ULT_1 = SkillDef{
	Name:        "Poziom 10 - Wytrzymałość",
	Path:        types.PathEndurance,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
	Description: "Zadaje przeciwnikowi obrażenia równe 100% ATK, jeśli cel jest pod wpływem efektu kontroli tłumu zada mu dodatkowe obrażenia w wysokości (100% pancerza i 100% obrony przed magią) * (0.5% Dodatkowego HP). Do końca walki traci 75% pancerza, 75% obrony i 75% maksymalnego zdrowia. W zamian dostaje 25% AD, a jego ataki zadają dodatkowe obrażenia w wysokości pozostałego pancerza + obrony przed magią na 10 tur, dodatkowo zyskuje 50% wampiryzmu.",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		dmg := ctx.Owner.GetStat(types.STAT_AD)

		for _, effect := range ctx.Target.GetAllEffects() {
			if effect.Effect == types.EFFECT_STUN || effect.Effect == types.EFFECT_TAUNTED {
				dmg += (ctx.Owner.GetStat(types.STAT_DEF) + ctx.Owner.GetStat(types.STAT_MR)) * (utils.PercentOf(ctx.Owner.GetStat(types.STAT_HP_PLUS), 5) / 10)
				break
			}
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_DMG,
			Target: ctx.Target.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionDamage{Damage: []types.Damage{{Value: dmg}}},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_DEC,
				Value:    75,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_DEF, IsPercent: true},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_DEC,
				Value:    75,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_HP, IsPercent: true},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_DEC,
				Value:    75,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_MR, IsPercent: true},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    20,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_AD, IsPercent: true},
			},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    50,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_OMNI_VAMP},
			},
		})

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Wytrzymałość - efekt 1",
				Description: "Zwiększenie obrażeń od ataku",
				Uuid:        uuid.New(),
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
				ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, _ types.FightInstance, _ any) any {
					return types.AttackTriggerMeta{Effects: []types.DamagePartial{{
						Value: owner.GetStat(types.STAT_DEF) + owner.GetStat(types.STAT_MR),
					}}}
				},
			},
		})

		return nil
	},
}

var END_ULT_2 = SkillDef{
	Name:        "Poziom 10 - Wytrzymałość",
	Path:        types.PathEndurance,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
	Description: "Tauntuje wszystkich wrogów do końca walki. Zadaje wszystkim wrogom 5% jego maksymalnego zdrowia, lecząc się o 200% zadanych obrażeń. Otrzymuje tarczę równą 25% jego maksymalnego zdrowia zwiększoną do 75% przy mniej niż 25% zdrowia. Po 10 turach, zadaje obrażenia wszystkim wrogom równe 10% maksymalnego zdrowia wroga.",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_TAUNT,
				Duration: -1,
			},
		})

		hpVal := ctx.Owner.GetStat(types.STAT_HP)
		baseDmg := utils.PercentOf(hpVal, 5)
		enemyCount := 0

		for _, enemy := range ctx.Fight.GetEnemiesFor(ctx.Owner.GetUUID()) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_DMG,
				Target: enemy.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionDamage{
					Damage: []types.Damage{{Value: baseDmg}},
				},
			})
			enemyCount++
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_HEAL, Value: utils.PercentOf(hpVal, 5) * enemyCount * 2},
		})

		if ctx.Owner.GetCurrentHP() < utils.PercentOf(hpVal, 25) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: ctx.Owner.GetUUID(),
				Meta:   types.ActionEffect{Effect: types.EFFECT_SHIELD, Value: utils.PercentOf(hpVal, 75), Duration: 10},
			})
		} else {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: ctx.Owner.GetUUID(),
				Meta:   types.ActionEffect{Effect: types.EFFECT_SHIELD, Value: utils.PercentOf(hpVal, 25), Duration: 10},
			})
		}

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Uuid:    uuid.New(),
				Trigger: types.Trigger{Type: types.TRIGGER_TYPE_NONE},
			},
			OnExpire: func(owner types.PlayerEntity, fight types.FightInstance) {
				for _, enemy := range fight.GetEnemiesFor(owner.GetUUID()) {
					fight.HandleAction(types.Action{
						Event:  types.ACTION_DMG,
						Target: enemy.GetUUID(),
						Source: owner.GetUUID(),
						Meta: types.ActionDamage{
							Damage: []types.Damage{
								{Value: utils.PercentOf(enemy.GetStat(types.STAT_HP), 10)},
							},
						},
					})
				}
			},
			Expire: 10,
		})

		return nil
	},
}

package inventory

import (
	"fmt"
	"sao/types"
	"sao/utils"
)

var SPC_LVL_1 = SkillDef{
	Name:        "Poziom 1 - Specjalista",
	Path:        types.PathSpecial,
	Level:       1,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Flags: types.FLAG_INSTANT_SKILL},
	Description: "Zwiększa losową statystykę (DEF, RES, SPD, ATK, AP) o 10% na jedną turę",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Percent", Description: "Zwiększa wartość procentową do 12%"},
		{Id: "Duration", Description: "Zwiększa czas trwania o 1 turę"},
	},
	DescriptionFunc: func(upgrades int) string {
		percent := 10
		if HasUpgrade(upgrades, 2) {
			percent = 12
		}

		duration := 1
		if HasUpgrade(upgrades, 3) {
			duration = 2
		}

		return fmt.Sprintf("Zwiększa losową statystykę (DEF, RES, SPD, ATK, AP) o %d%% na %d tur.", percent, duration)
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
			baseIncrease = 12
		}

		if ctx.HasUpgrade(3) {
			baseDuration++
		}

		randomStat := utils.RandomElement(
			[]types.Stat{types.STAT_DEF, types.STAT_MR, types.STAT_SPD, types.STAT_AD, types.STAT_AP},
		)

		ctx.Fight.SendMessage(
			ctx.Fight.GetChannelId(),
			types.Message{Content: fmt.Sprintf("Zwiększono statystykę %s o %d%% na %d tur", types.StatToString[randomStat], baseIncrease, baseDuration)},
			false,
		)

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Target.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    baseIncrease,
				Duration: baseDuration,
				Meta:     types.ActionEffectStat{Stat: randomStat, IsPercent: true},
			},
		})

		return nil
	},
}

var SPC_LVL_2 = SkillDef{
	Name:        "Poziom 2 - Specjalista",
	Path:        types.PathSpecial,
	Level:       2,
	Cost:        -1,
	CD:          -1,
	Trigger:     types.Trigger{Type: types.TRIGGER_TYPE_NONE},
	Description: "Otrzymujesz 5 kradzieży życia",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Skill", Description: "Kradzież życia działa na umiejętności"},
		{Id: "Increase", Description: "Zwiększa otrzymywaną statystykę do 10"},
		{Id: "ShieldInc", Description: "Moc leczenia i tarcz (na sobie) zwiększona o 20%"},
	},
	DescriptionFunc: func(upgrades int) string {
		vampValue := 5
		vampType := "kradzieży życia"

		if HasUpgrade(upgrades, 1) {
			vampType = "wampiryzmu"
		}

		if HasUpgrade(upgrades, 2) {
			vampValue += 5
		}

		additionalEffect := ""
		if HasUpgrade(upgrades, 3) {
			additionalEffect = "\nLeczenie i tarcze (na sobie) zwiększone o 20%."
		}

		return fmt.Sprintf("Otrzymujesz %d %s.%s", vampValue, vampType, additionalEffect)
	},
	StatsFunc: func(upgrades int) map[types.Stat]int {
		stats := map[types.Stat]int{}

		vampValue := 5
		vampType := types.STAT_ATK_VAMP

		if HasUpgrade(upgrades, 1) {
			vampType = types.STAT_OMNI_VAMP
		}

		if HasUpgrade(upgrades, 2) {
			vampValue = 10
		}

		if HasUpgrade(upgrades, 3) {
			stats[types.STAT_HEAL_SELF] = 20
		}

		stats[vampType] = vampValue

		return stats
	},
}

var SPC_LVL_3 = SkillDef{
	Name:        "Poziom 3 - Specjalista",
	Path:        types.PathSpecial,
	Level:       3,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
	Description: "Zadaje 25 obrażeń nieuchronnych i leczy o 20% zadanych obrażeń",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Damage", Description: "Obrażenia zwiększone o 30 + 10%AP + 10%ATK"},
		{Id: "Heal", Description: "Przelicznik leczenie zwiększony do 25%"},
	},
	DescriptionFunc: func(upgrades int) string {
		dmgValue := "25"
		healValue := 20

		if HasUpgrade(upgrades, 2) {
			dmgValue = "55 + 10%AP + 10%ATK"
		}

		if HasUpgrade(upgrades, 3) {
			healValue = 25
		}

		return fmt.Sprintf("Zadaje %s obrażeń nieuchronnych i leczy o %d%% zadanych obrażeń", dmgValue, healValue)
	},
	CooldownFunc: func(upgrades int, base int) int {
		if HasUpgrade(upgrades, 1) {
			return base - 1
		}
		return base
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		baseDmg := 25
		baseHeal := 20

		if ctx.HasUpgrade(2) {
			baseDmg = 35 + utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 10)
			baseDmg += utils.PercentOf(ctx.Owner.GetStat(types.STAT_AD), 10)
		}

		if ctx.HasUpgrade(3) {
			baseHeal = 25
		}

		healValue := utils.PercentOf(baseDmg, baseHeal)

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_DMG,
			Target: ctx.Target.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionDamage{Damage: []types.Damage{{Type: types.DMG_TRUE, Value: baseDmg}}},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_HEAL, Value: healValue},
		})

		return nil
	},
}

var SPC_LVL_4 = SkillDef{
	Name:        "Poziom 4 - Specjalista",
	Path:        types.PathSpecial,
	Level:       4,
	CD:          5,
	Cost:        2,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Pożycza umiejętność sojusznika",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Cost", Description: "Zmniejsza koszt o 1"},
		{Id: "Duration", Description: "Umiejętność wygasa do końca walki"},
	},
	DescriptionFunc: func(upgrades int) string {
		duration := "na jedną turę"
		if HasUpgrade(upgrades, 3) {
			duration = "do końca walki"
		}
		return fmt.Sprintf("Pożycza umiejętność sojusznika %s.", duration)
	},
	CooldownFunc: func(upgrades int, base int) int {
		if HasUpgrade(upgrades, 1) {
			return base - 1
		}
		return base
	},
	CostFunc: func(upgrades int) int {
		if HasUpgrade(upgrades, 2) {
			return 1
		}
		return 2
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		tempSkill := ctx.Target.(types.PlayerEntity).GetLvlSkill(ctx.Meta.(types.SkillChoice).Choice)

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value:      tempSkill,
			Expire:     1,
			AfterUsage: ctx.HasUpgrade(3),
		})

		return nil
	},
}

var SPC_LVL_5 = SkillDef{
	Name:        "Poziom 5 - Specjalista",
	Path:        types.PathSpecial,
	Level:       5,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Flags: types.FLAG_INSTANT_SKILL},
	Description: "Zmniejsza SPD do początkowej wartości, zwiększa kolejny atak o procent zabranej statystyki",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Skill", Description: "Zwiększa także obrażenia umiejętności"},
		{Id: "Duration", Description: "Efekt utrzymuje się przez całą turę"},
		{Id: "DmgReduction", Description: "Podczas trwania zmniejsza obrażenia o 10%"},
	},
	DescriptionFunc: func(upgrades int) string {
		trigger := ""
		if HasUpgrade(upgrades, 1) {
			trigger += " lub umiejętność"
		}

		effectDuration := "kolejny"
		if HasUpgrade(upgrades, 2) {
			effectDuration = ""
		}

		resist := ""
		if HasUpgrade(upgrades, 3) {
			resist = "\nPodczas trwania zmniejsza obrażenia o 10%"
		}

		return fmt.Sprintf("Zmniejsza SPD do początkowej wartości na jedną turę. Zwiększa%s atak%s o zabraną wartość.%s", effectDuration, trigger, resist)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		spdReduction := ctx.Owner.GetStat(types.STAT_SPD) - ctx.Owner.GetDefaultStat(types.STAT_SPD)

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_DEC,
				Value:    spdReduction,
				Duration: 1,
				Meta:     types.ActionEffectStat{Stat: types.STAT_SPD},
			},
		})

		ctx.Fight.SendMessage(
			ctx.Fight.GetChannelId(),
			types.Message{Content: fmt.Sprintf("Zwiększenie obrażeń wynosi %d", spdReduction)},
			false,
		)

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Poziom 5 - Specjalista - Efekt",
				Description: "Poziom 5 - Specjalista - Efekt",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
				ExecuteFunc: func(_ types.PlayerEntity, _ types.Entity, _ types.FightInstance, meta any) any {
					tempMeta := meta.(types.AttackTriggerMeta)
					for _, effect := range tempMeta.Effects {
						effect.Value = utils.PercentOf(effect.Value, 20)
					}
					return tempMeta
				},
			},
			Expire:     1,
			AfterUsage: ctx.HasUpgrade(2),
		})

		if ctx.HasUpgrade(3) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: ctx.Owner.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_RESIST,
					Value:    10,
					Duration: 1,
					Meta:     types.ActionEffectResist{IsPercent: true, DmgType: 4},
				},
			})
		}

		return nil
	},
}

var SPC_LVL_6 = SkillDef{
	Name:        "Poziom 6 - Specjalista",
	Path:        types.PathSpecial,
	Level:       6,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
	Description: "Zmniejsza leczenie i tarcze przeciwnika o 10%",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Duration", Description: "Efekt trwa przez dwie tury"},
		{Id: "EffectIncrease", Description: "Zwiększa redukcje do 20%"},
		{Id: "Damage", Description: "Zadaje obrażenia równe 1% maks HP celu"},
	},
	DescriptionFunc: func(upgrades int) string {
		duration := "jedną turę"
		if HasUpgrade(upgrades, 1) {
			duration = "dwie tury"
		}

		effectIncrease := 10
		if HasUpgrade(upgrades, 2) {
			effectIncrease = 20
		}

		damage := ""
		if HasUpgrade(upgrades, 3) {
			damage = "\nZadaje obrażenia równe 1% maks HP celu"
		}

		return fmt.Sprintf("Zmniejsza leczenie i tarcze przeciwnika o %d%% na %s.%s", effectIncrease, duration, damage)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		effectValue := 10
		if ctx.HasUpgrade(2) {
			effectValue = 20
		}

		duration := 1
		if ctx.HasUpgrade(1) {
			duration++
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Target.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_DEC,
				Value:    effectValue,
				Duration: duration,
				Meta:     types.ActionEffectStat{Stat: types.STAT_HEAL_SELF},
			},
		})

		if ctx.HasUpgrade(3) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_DMG,
				Target: ctx.Target.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionDamage{
					Damage: []types.Damage{{Type: types.DMG_TRUE, Value: ctx.Target.GetStat(types.STAT_HP) / 100}},
				},
			})
		}

		return nil
	},
}

var SPC_ULT_1 = SkillDef{
	Name:        "Poziom 10 - Specjalista",
	Path:        types.PathSpecial,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Jesteś niemożliwy do trafienia przez 10 tur. Spowalniasz do bazowej wartości SPD, wszyscy sojusznicy otrzymują połowe dodatkowej prędkości. Gdy jesteś niemożliwy do trafienia twoje ataki zadają 50% mniej obrażeń ale za to przywracają 1many i dają ci 10 SPD i 5 DGD do końca walki.",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		valueIncrease := ctx.Owner.GetStat(types.STAT_SPD) - ctx.Owner.GetDefaultStat(types.STAT_SPD)

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Owner.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_DEC,
				Value:    valueIncrease,
				Duration: 10,
				Meta:     types.ActionEffectStat{Stat: types.STAT_SPD},
			},
		})

		for _, entity := range ctx.Fight.GetAlliesFor(ctx.Owner.GetUUID()) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: entity.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_STAT_INC,
					Value:    valueIncrease,
					Duration: 10,
					Meta:     types.ActionEffectStat{Stat: types.STAT_SPD},
				},
			})
		}

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:    "Poziom 10 - Specjalista - Efekt 1",
				Trigger: types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
				ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fightInstance types.FightInstance, _ any) any {
					owner.RestoreMana(1)

					fightInstance.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Target: owner.GetUUID(),
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    10,
							Duration: -1,
							Meta:     types.ActionEffectStat{Stat: types.STAT_SPD},
						},
					})

					fightInstance.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Target: owner.GetUUID(),
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    5,
							Duration: -1,
							Meta:     types.ActionEffectStat{Stat: types.STAT_AGL},
						},
					})

					return types.AttackTriggerMeta{Effects: []types.DamagePartial{{Percent: true, Value: -50, Type: types.DMG_PHYSICAL}}}
				},
			},
			Expire: 10,
		})

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:    "Poziom 10 - Specjalista - Efekt 2",
				Trigger: types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_DAMAGE_GOT_HIT},
				ExecuteFunc: func(_ types.PlayerEntity, _ types.Entity, _ types.FightInstance, _ any) any {
					return types.AttackTriggerMeta{
						Effects:    []types.DamagePartial{},
						ShouldMiss: true,
					}
				},
			},
			Expire: 10,
		})

		return nil
	},
}

var SPC_ULT_2 = SkillDef{
	Name:        "Poziom 10 - Specjalista",
	Path:        types.PathSpecial,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Usuwasz negatywne efekty sojuszników. Leczysz wszystkich sojuszników o 25% ich maksymalnego zdrowia, otrzymują tarczę w wysokości 20% twojego HP. Za każdego sojusznika otrzymujesz 10 SPD do końca walki. Efekt pasywny: za każde 10 dodatkowego SPD twoje obrażenia są zwiększone o 5%",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		allies := ctx.Fight.GetAlliesFor(ctx.Owner.GetUUID())

		for _, entity := range allies {
			entity.Cleanse()

			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect: types.EFFECT_HEAL,
					Value:  utils.PercentOf(entity.GetStat(types.STAT_HP), 25),
				},
			})

			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect: types.EFFECT_SHIELD,
					Value:  utils.PercentOf(ctx.Owner.GetStat(types.STAT_HP), 20),
				},
			})
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STAT_INC,
				Value:    10 * len(allies),
				Duration: -1,
				Meta:     types.ActionEffectStat{Stat: types.STAT_SPD},
			},
		})

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:    "Poziom 10 - Specjalista - Efekt",
				Trigger: types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
				ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, _ types.FightInstance, _ any) any {
					statDiff := owner.GetStat(types.STAT_SPD) - owner.GetDefaultStat(types.STAT_SPD)
					percentChange := 0
					for statDiff > 10 {
						percentChange++
						statDiff -= 10
					}
					return types.AttackTriggerMeta{
						Effects: []types.DamagePartial{{Percent: true, Value: percentChange * 5, Type: types.DMG_PHYSICAL}},
					}
				},
			},
			Expire: -1,
		})

		return nil
	},
}

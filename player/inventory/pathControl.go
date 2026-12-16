package inventory

import (
	"fmt"
	"sao/battle/mobs"
	"sao/types"
	"sao/utils"
	"slices"

	"github.com/google/uuid"
)

var CON_LVL_1 = SkillDef{
	Name: "Poziom 1 - kontrola",
	Path: types.PathControl,
	Trigger: types.Trigger{
		Type: types.TRIGGER_ACTIVE,
		Target: &types.TargetTrigger{
			Target:     types.TARGET_ENEMY,
			MaxTargets: 1,
		},
	},
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Speed", Description: "Zwiększa SPD użytkownika o 10 na 1 turę"},
		{Id: "Slow", Description: "Po zakończeniu ogłuszenia zmniejsza SPD przeciwnika o 10 na 1 turę."},
	},
	Description: "Ogłusza przeciwnika na jedną turę",
	Level:       1,

	DescriptionFunc: func(upgrades int) string {
		upgradeSegment := []string{"", ""}

		if HasUpgrade(upgrades, 1) {
			upgradeSegment[0] = "\nPo użyciu daje 10 SPD na 1 turę."
		}

		if HasUpgrade(upgrades, 2) {
			upgradeSegment[1] = "\nPo zakończeniu ogłuszenia zmniejsza SPD celu o 10 przez 1 turę"
		}

		return "Ogłusza przeciwnika na jedną turę." + upgradeSegment[0] + upgradeSegment[1]
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		if ctx.HasUpgrade(2) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: ctx.Target.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_STAT_INC,
					Value:    10,
					Duration: 1,
					Meta:     types.ActionEffectStat{Stat: types.STAT_SPD},
				},
			})
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Target.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionEffect{
				Effect:   types.EFFECT_STUN,
				Duration: 1,
				OnExpire: func(owner types.Entity, fightInstance types.FightInstance, _ types.ActionEffect) {
					if !HasUpgrade(owner.(types.PlayerEntity).GetUpgrades(1), 3) {
						return
					}

					fightInstance.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Target: ctx.Target.GetUUID(),
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_DEC,
							Value:    10,
							Duration: 1,
							Meta:     types.ActionEffectStat{Stat: types.STAT_SPD},
						},
					})
				},
			},
		})

		return nil
	},
	CooldownFunc: func(upgrades int, base int) int {
		if HasUpgrade(upgrades, 1) {
			return base - 1
		}

		return base
	},
}

var CON_LVL_2_UUID = uuid.MustParse("00000000-0001-0000-0000-000000000001")

var CON_LVL_2 = SkillDef{
	Name:        "Poziom 2 - Kontrola",
	Path:        types.PathControl,
	Level:       2,
	Cost:        -1,
	CD:          -1,
	Trigger:     types.Trigger{Type: types.TRIGGER_TYPE_NONE},
	Description: "Otrzymujesz 5 SPD i AGL",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "OnHit", Description: "Po trafieniu ataku zmniejsza SPD przeciwnika o 10 na 1 turę"},
		{Id: "Increase", Description: "Zwiększa wartości pasywne do 10 SPD i AGL"},
		{Id: "OnHit", Description: "Po trafieniu ataku zmniejsza AGL przeciwnika o 10 na 1 turę"},
	},
	DescriptionFunc: func(upgrades int) string {
		upgradeSegment := []string{"", "", ""}

		statValue := 5
		if HasUpgrade(upgrades, 2) {
			statValue = 10
		}
		if HasUpgrade(upgrades, 1) {
			upgradeSegment[0] = "\nPo trafieniu przeciwnika zmniejsza jego SPD o 10 na 1 turę."
		}
		if HasUpgrade(upgrades, 3) {
			upgradeSegment[1] = "\nPo trafieniu przeciwnika zmniejsza jego AGL o 10 na 1 turę."
		}
		if HasUpgrade(upgrades, 1) && HasUpgrade(upgrades, 3) {
			upgradeSegment[0] = ""
			upgradeSegment[1] = ""
			upgradeSegment[2] = "\nPo trafieniu przeciwnika zmniejsza jego SPD i AGL o 10 na 1 turę."
		}

		return fmt.Sprintf("Otrzymujesz %d SPD i AGL. %s%s%s", statValue, upgradeSegment[0], upgradeSegment[1], upgradeSegment[2])
	},
	StatsFunc: func(upgrades int) map[types.Stat]int {
		if HasUpgrade(upgrades, 2) {
			return map[types.Stat]int{types.STAT_SPD: 10, types.STAT_AGL: 10}
		}
		return map[types.Stat]int{types.STAT_SPD: 5, types.STAT_AGL: 5}
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		if ctx.HasUpgrade(1) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: ctx.Target.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_STAT_DEC,
					Value:    10,
					Duration: 1,
					Meta:     types.ActionEffectStat{Stat: types.STAT_SPD, IsPercent: false},
				},
			})
		}

		if ctx.HasUpgrade(3) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: ctx.Target.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_STAT_DEC,
					Value:    10,
					Duration: 1,
					Meta:     types.ActionEffectStat{Stat: types.STAT_AGL, IsPercent: false},
				},
			})
		}

		return nil
	},
}

var CON_LVL_3 = SkillDef{
	Name:        "Poziom 3 - Kontrola",
	Path:        types.PathControl,
	Level:       3,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Usuwa wszystkie negatywne efekty",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Ally", Description: "Celem umiejętności może być sojusznik"},
		{Id: "Cooldown", Description: "Zmniejsza czas odnowienia o 1 turę"},
		{Id: "Cost", Description: "Umiejętność nie kosztuje many"},
	},
	DescriptionFunc: func(upgrades int) string {
		upgradeSegment := ""
		if HasUpgrade(upgrades, 1) {
			upgradeSegment = " Można użyć na sojuszniku"
		}
		return "Usuwa wszystkie negatywne efekty." + upgradeSegment
	},
	CooldownFunc: func(upgrades int, base int) int {
		if HasUpgrade(upgrades, 2) {
			return base - 1
		}
		return base
	},
	CostFunc: func(upgrades int) int {
		if HasUpgrade(upgrades, 3) {
			return 0
		}
		return 1
	},
	TriggerFunc: func(upgrades int) types.Trigger {
		baseTarget := types.TARGET_SELF
		if HasUpgrade(upgrades, 1) {
			baseTarget |= types.TARGET_ALLY
		}
		return types.Trigger{
			Type:   types.TRIGGER_ACTIVE,
			Flags:  types.FLAG_IGNORE_CC,
			Target: &types.TargetTrigger{Target: baseTarget, MaxTargets: 1},
		}
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ctx.Target.Cleanse()
		return nil
	},
}

var CON_LVL_4 = SkillDef{
	Name:        "Poziom 4 - Kontrola",
	Path:        types.PathControl,
	Level:       4,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Po trafieniu ataku zmniejsza CD wszystkich umiejętności o 1",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Ripple", Description: "Przy aktywacji efektu dodatkowo zada 20% obrażeń ataku losowemu przeciwnikowi"},
		{Id: "CanMiss", Description: "Zmienia warunek aktywacji na 'przy kolejnym ataku' (wcześniej 'przy kolejnym trafionym ataku')"},
	},
	DescriptionFunc: func(upgrades int) string {
		upgradeSegment := []string{" trafiony", ""}
		if HasUpgrade(upgrades, 1) {
			upgradeSegment[1] = "Dodatkowo losowy przeciwnik dostanie obrażenia w wysokości 20% ataku"
		}
		if !HasUpgrade(upgrades, 2) {
			upgradeSegment[0] = ""
		}
		return "Kolejny" + upgradeSegment[0] + " atak zmniejszy CD wszystkich umiejętności o 1." + upgradeSegment[1]
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ripple := ctx.HasUpgrade(1)

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Kontrola 4 - Efekt",
				Description: "Kolejny trafiony atak zmniejszy CD wszystkich umiejętności o 1",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_HIT},
				ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fightInstance types.FightInstance, meta any) any {
					owner.ReduceCooldowns(types.TRIGGER_TURN)

					if ripple {
						dmgValue := 0
						for _, damage := range meta.(types.AttackTriggerMeta).Effects {
							dmgValue += damage.Value
						}
						fightInstance.HandleAction(types.Action{
							Event:  types.ACTION_DMG,
							Target: utils.RandomElement(fightInstance.GetEnemiesFor(owner.GetUUID())).GetUUID(),
							Source: owner.GetUUID(),
							Meta: types.ActionDamage{
								Damage: []types.Damage{{
									Type:  types.DMG_PHYSICAL,
									Value: utils.PercentOf(dmgValue, 20),
								}},
							},
						})
					}

					return nil
				},
			},
			Expire:     1,
			AfterUsage: true,
		})

		return nil
	},
}

var CON_LVL_5_ENTITY_TYPE = uuid.MustParse("00000000-ffff-ffff-0000-000000000002")

var CON_LVL_5 = SkillDef{
	Name:        "Poziom 5 - Kontrola",
	Path:        types.PathControl,
	Level:       5,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Tworzy klona który ma 25% statystyk (DEF, RES, SPD, ATK, AP, HP) użytkownika i utrzymuje się 5 tur.",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Actions", Description: "Klon ma 20% szans na użycie umiejętności"},
		{Id: "Stats", Description: "Klon ma 50% statystyk"},
		{Id: "MaxCount", Description: "Limit klonów zwiększa się do 2. Po przyzwaniu klon prowokuje wszystkich przeciwników"},
	},
	DescriptionFunc: func(upgrades int) string {
		ratio := 25
		if HasUpgrade(upgrades, 2) {
			ratio = 50
		}

		cloneCount := 1
		summonEffect := ""
		if HasUpgrade(upgrades, 3) {
			cloneCount = 2
			summonEffect = "Po przyzwaniu klon prowokuje wszystkich przeciwników"
		}

		skillUsage := ""
		if HasUpgrade(upgrades, 1) {
			skillUsage = " Klon ma 20% szans na użycie umiejętności."
		}

		return fmt.Sprintf("Tworzy klona który ma %d%% statystyk (DEF, RES, SPD, ATK, AP, HP) użytkownika i utrzymuje się 5 tur.%s Max ilość klonów %d.  %s", ratio, skillUsage, cloneCount, summonEffect)
	},
	CanUseFunc: func(owner types.PlayerEntity, fightInstance types.FightInstance) bool {
		maxNumber := 1
		if HasUpgrade(owner.GetUpgrades(5), 3) {
			maxNumber = 2
		}
		return fightInstance.CanSummon(CON_LVL_5_ENTITY_TYPE, maxNumber)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		percentValue := 25
		if ctx.HasUpgrade(2) {
			percentValue = 50
		}

		var customAction func(self *mobs.SummonEntity, f types.FightInstance) []types.Action
		if ctx.HasUpgrade(1) {
			customAction = func(self *mobs.SummonEntity, f types.FightInstance) []types.Action {
				actions := make([]types.Action, 0)
				if utils.RandomNumber(1, 100) <= 20 {
					self.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
						Value:      utils.RandomElement(ctx.Owner.GetSkills()),
						Expire:     1,
						AfterUsage: true,
						Either:     true,
					})
				}
				return actions
			}
		}

		var onSummon func(f types.FightInstance, summonEntity *mobs.SummonEntity)
		if ctx.HasUpgrade(3) {
			onSummon = func(f types.FightInstance, summonEntity *mobs.SummonEntity) {
				f.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: summonEntity.GetUUID(),
					Target: summonEntity.GetUUID(),
					Meta:   types.ActionEffect{Effect: types.EFFECT_TAUNT, Value: 1, Duration: 1},
				})
			}
		}

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_SUMMON,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionSummon{
				Flags:       types.SUMMON_FLAG_EXPIRE,
				ExpireTimer: 5,
				EntityType:  CON_LVL_5_ENTITY_TYPE,
				Entity: &mobs.SummonEntity{
					Owner:     ctx.Owner.GetUUID(),
					UUID:      uuid.New(),
					Name:      "Klon " + ctx.Owner.GetName(),
					CurrentHP: utils.PercentOf(ctx.Owner.GetStat(types.STAT_HP), percentValue),
					Stats: map[types.Stat]int{
						types.STAT_DEF: utils.PercentOf(ctx.Owner.GetStat(types.STAT_DEF), percentValue),
						types.STAT_MR:  utils.PercentOf(ctx.Owner.GetStat(types.STAT_MR), percentValue),
						types.STAT_SPD: utils.PercentOf(ctx.Owner.GetStat(types.STAT_SPD), percentValue) + 40,
						types.STAT_AD:  utils.PercentOf(ctx.Owner.GetStat(types.STAT_AD), percentValue),
						types.STAT_AP:  utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), percentValue),
					},
					TempSkill:    make([]*types.WithExpire[types.PlayerSkill], 0),
					Effects:      make([]types.ActionEffect, 0),
					CustomAction: customAction,
					OnSummon:     onSummon,
				},
			},
		})

		return nil
	},
}

var CON_LVL_6 = SkillDef{
	Name:        "Poziom 6 - Kontrola",
	Path:        types.PathControl,
	Level:       6,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
	Description: "Ty i wybrany wróg zostajecie ogłuszeni na jedną turę.",
	Upgrades: []types.PlayerSkillUpgrade{
		{Id: "Damage", Description: "Dodatkowo zadaje 100% AP obrażeń przeciwnikowi."},
		{Id: "Shield", Description: "Ty oraz sojusznik o najmniejszym zdrowiu otrzymuje tarczę o wartości 50% AP"},
	},
	DescriptionFunc: func(upgrades int) string {
		damage := ""
		if HasUpgrade(upgrades, 1) {
			damage = ", dodatkowo przeciwnik otrzymuje obrażenia magiczne w wysokości 100% AP."
		}

		shield := ""
		if HasUpgrade(upgrades, 2) {
			shield = "Ty oraz sojusznik o najmniejszym zdrowiu otrzymuje tarczę o wartości 50% AP."
		}

		return fmt.Sprintf("Ty i wybrany wróg zostajecie ogłuszeni na jedną turę%s. %s", damage, shield)
	},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Target: ctx.Target.GetUUID(),
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_STUN, Duration: 1},
		})

		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_EFFECT,
			Source: ctx.Owner.GetUUID(),
			Meta:   types.ActionEffect{Effect: types.EFFECT_STUN, Duration: 1},
		})

		if ctx.HasUpgrade(1) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_DMG,
				Target: ctx.Target.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionDamage{
					Damage:   []types.Damage{{Type: types.DMG_MAGICAL, Value: ctx.Owner.GetStat(types.STAT_AP)}},
					CanDodge: false,
				},
			})
		}

		if ctx.HasUpgrade(2) {
			allies := ctx.Fight.GetAlliesFor(ctx.Owner.GetUUID())
			if len(allies) > 0 {
				slices.SortFunc(allies, func(entPrev, entNext types.Entity) int {
					return entPrev.GetStat(types.STAT_HP) - entNext.GetStat(types.STAT_HP)
				})

				ctx.Fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Target: allies[0].GetUUID(),
					Source: ctx.Owner.GetUUID(),
					Meta: types.ActionEffect{
						Effect: types.EFFECT_SHIELD, Value: utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 50), Duration: 1,
					},
				})
			}

			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: ctx.Owner.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect: types.EFFECT_SHIELD, Value: utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 50), Duration: 1,
				},
			})
		}

		return nil
	},
}

var CON_ULT_1 = SkillDef{
	Name:        "Poziom 10 - kontrola",
	Path:        types.PathControl,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Tworzy pulsujące pole energetyczne zadające obrażenia równe 1% maks. HP co rundę wszystkim wrogom. Pole trwa 10 tur. Przeciwnicy zaatakowani podczas trwania umiejętności zostaną spowolnieni o 10 a obrażenia przez nich otrzymywane są zwiększone o 20% przy okazji nie mogą używać umiejętności. Użytkownik dostaje 10 SPD i regeneruje 1% maks zdrowia co turę podczas działania umiejętności. Po zakończeniu zadaje wszystkim wrogom 75% AP i ogłusza ich na jedną turę.",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Kontrola 10 - Efekt",
				Description: "Co ture zadaje wszystkim wrogom 1% maks HP.",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_TURN},
				ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fightInstance types.FightInstance, _ any) any {
					for _, enemy := range fightInstance.GetEnemiesFor(owner.GetUUID()) {
						fightInstance.HandleAction(types.Action{
							Event:  types.ACTION_DMG,
							Target: enemy.GetUUID(),
							Source: owner.GetUUID(),
							Meta: types.ActionDamage{
								Damage: []types.Damage{{
									Type:  types.DMG_TRUE,
									Value: utils.PercentOf(enemy.GetStat(types.STAT_HP), 1),
								}},
								CanDodge: false,
							},
						})
					}
					return nil
				},
			},
			Expire: 10,
			OnExpire: func(owner types.PlayerEntity, fight types.FightInstance) {
				for _, enemy := range fight.GetEnemiesFor(owner.GetUUID()) {
					fight.HandleAction(types.Action{
						Event:  types.ACTION_DMG,
						Target: enemy.GetUUID(),
						Source: owner.GetUUID(),
						Meta: types.ActionDamage{
							Damage: []types.Damage{{
								Type:  types.DMG_MAGICAL,
								Value: utils.PercentOf(owner.GetStat(types.STAT_AP), 75),
							}},
						},
					})

					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Target: enemy.GetUUID(),
						Source: owner.GetUUID(),
						Meta:   types.ActionEffect{Effect: types.EFFECT_STUN, Duration: 1},
					})
				}
			},
		})

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Kontrola 10 - Efekt",
				Description: "Zaatakowanie wroga zmniejsza jego SPD o 10",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_HIT},
				ExecuteFunc: func(owner types.PlayerEntity, target types.Entity, fightInstance types.FightInstance, _ any) any {
					fightInstance.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Target: target.GetUUID(),
						Source: owner.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_DEC,
							Value:    10,
							Duration: 1,
							Meta:     types.ActionEffectStat{Stat: types.STAT_SPD, IsPercent: false},
						},
					})
					return nil
				},
			},
			Expire: 10,
		})

		for _, enemy := range ctx.Fight.GetEnemiesFor(ctx.Owner.GetUUID()) {
			ctx.Fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Target: enemy.GetUUID(),
				Source: ctx.Owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_RESIST,
					Value:    -20,
					Duration: 1,
					Meta:     types.ActionEffectResist{IsPercent: true, DmgType: 4},
				},
			})
		}

		ctx.Owner.AppendTempSkill(types.WithExpire[types.PlayerSkill]{
			Value: types.SimpleSkill{
				Name:        "Kontrola 10 - Efekt",
				Description: "Daje 10 SPD i leczy o 1% maksymalnego HP na turę",
				Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_TURN},
				ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fightInstance types.FightInstance, _ any) any {
					fightInstance.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Target: owner.GetUUID(),
						Meta:   types.ActionEffect{Effect: types.EFFECT_HEAL, Value: utils.PercentOf(owner.GetStat(types.STAT_HP), 1)},
					})
					return nil
				},
			},
			Expire: 10,
		})

		return nil
	},
}

var CON_ULT_2_ENTITY_TYPE = uuid.MustParse("00000000-ffff-ffff-0000-000000000003")

var CON_ULT_2 = SkillDef{
	Name:        "Poziom 10 - kontrola",
	Path:        types.PathControl,
	Level:       10,
	CD:          10,
	Cost:        1,
	Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
	Description: "Przyzywa golema który uderza w ziemie zadając 100% AP i ogłuszając wszystkich wrogów na jedną turę. Golem nakłada na wszystkich sojuszników tarczę w wysokości 100% AP i trwa póki golem żyje lub zostanie zniszczona. Golem prowokuje wszystkich przeciwników. Przy uderzeniu wroga golem leczy się o 20% zadanych obrażeń.\nJego statystyki to:\nHP: HP gracza + 200% AP\nAD: AD gracza + 50% AP\nPancerz i odporność na magię: 200% użytkownika\nPo zakończeniu walki umiera.",
	Upgrades:    []types.PlayerSkillUpgrade{},
	UpgradableExecuteFunc: func(ctx types.SkillContext) any {
		ctx.Fight.HandleAction(types.Action{
			Event:  types.ACTION_SUMMON,
			Source: ctx.Owner.GetUUID(),
			Meta: types.ActionSummon{
				Flags:      types.SUMMON_FLAG_ATTACK,
				EntityType: CON_ULT_2_ENTITY_TYPE,
				Entity: &mobs.SummonEntity{
					Owner:     ctx.Owner.GetUUID(),
					UUID:      uuid.New(),
					Name:      "Golem " + ctx.Owner.GetName(),
					CurrentHP: ctx.Owner.GetStat(types.STAT_HP) + utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 200),
					Stats: map[types.Stat]int{
						types.STAT_HP:       ctx.Owner.GetStat(types.STAT_HP) + utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 200),
						types.STAT_AD:       ctx.Owner.GetStat(types.STAT_AD) + utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 50),
						types.STAT_DEF:      utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 200),
						types.STAT_MR:       utils.PercentOf(ctx.Owner.GetStat(types.STAT_AP), 200),
						types.STAT_ATK_VAMP: 20,
					},
					TempSkill: make([]*types.WithExpire[types.PlayerSkill], 0),
					Effects:   make([]types.ActionEffect, 0),
					OnSummon: func(f types.FightInstance, summonEntity *mobs.SummonEntity) {
						f.HandleAction(types.Action{
							Event:  types.ACTION_EFFECT,
							Source: summonEntity.GetUUID(),
							Meta:   types.ActionEffect{Effect: types.EFFECT_TAUNT, Duration: -1},
						})
					},
				},
			},
		})

		return nil
	},
}

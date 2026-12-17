package fury

import (
	"sao/types"
	"sao/utils"

	"github.com/google/uuid"
)

var (
	reimiT1UUID      = uuid.MustParse("20000000-0000-0000-0000-000000000201")
	reimiT2aUUID     = uuid.MustParse("20000000-0000-0000-0000-000000000202")
	reimiT2bUUID     = uuid.MustParse("20000000-0000-0000-0000-000000000203")
	reimiT3UUID      = uuid.MustParse("20000000-0000-0000-0000-000000000204")
	reimiT3RegenUUID = uuid.MustParse("20000000-0000-0000-0000-000000000205")
	reimiT4bUUID     = uuid.MustParse("20000000-0000-0000-0000-000000000206")
	reimiT5UUID      = uuid.MustParse("20000000-0000-0000-0000-000000000207")
)

func NewReimi(master *uuid.UUID) *Fury {
	f := &Fury{
		ID:               "reimi",
		Name:             "Reimi",
		Order:            "Niepowiązane",
		Class:            "Wsparcie",
		Description:      "Opiekuńcza Furia wsparcia. Skaluje HP, moc leczenia, AP i odporności.",
		Master:           master,
		CurrentTier:      1,
		SelectedVariants: make(map[int]int),
		Cooldowns:        make(map[uuid.UUID]int),
		XP:               FuryXP{LVL: 1, XP: 0},
		LvlStats: func(lvl int, tier int) map[types.Stat]int {
			return map[types.Stat]int{
				types.STAT_HP:         lvl * (10 + tier*5),
				types.STAT_HEAL_POWER: lvl * 1,
			}
		},
	}

	reimiT1 := types.SimpleSkill{
		Name:        "Łaska Opieki",
		Description: "Pasywnie zwiększa otrzymywane leczenie całej drużyny o 15%.",
		Uuid:        reimiT1UUID,
		Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_TURN},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			for _, ally := range fight.GetAlliesFor(owner.GetUUID()) {
				if ally.GetCurrentHP() <= 0 {
					continue
				}
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: ally.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_STAT_INC,
						Value:    15,
						Duration: 1,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectStat{Stat: types.STAT_HEAL_SELF, IsPercent: false},
					},
				})
			}
			return nil
		},
	}

	reimiT2a := types.SimpleSkill{
		Name:        "Zasłona Reimi",
		Description: "Zmniejsza wszystkie obrażenia otrzymane w następnej turze o 35%.",
		Uuid:        reimiT2aUUID,
		Cost:        2,
		CD:          3,
		Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: owner.GetUUID(),
				Target: owner.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_RESIST,
					Value:    35,
					Duration: 1,
					Uuid:     uuid.New(),
					Meta:     types.ActionEffectResist{All: true},
				},
			})
			return nil
		},
	}

	reimiT2b := types.SimpleSkill{
		Name:        "Ciernie Światła",
		Description: "Gdy wróg cię trafi, odbija w niego 25% DEF + 25% MR obrażeń magicznych.",
		Uuid:        reimiT2bUUID,
		Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_GOT_HIT},
		ExecuteFunc: func(owner types.PlayerEntity, target types.Entity, fight types.FightInstance, _ any) any {
			if target == nil || target.GetUUID() == owner.GetUUID() {
				return nil
			}
			dmg := max(5, utils.PercentOf(owner.GetStat(types.STAT_DEF), 25)+utils.PercentOf(owner.GetStat(types.STAT_MR), 25))
			fight.HandleAction(types.Action{
				Event:  types.ACTION_DMG,
				Source: owner.GetUUID(),
				Target: target.GetUUID(),
				Meta: types.ActionDamage{
					Damage:   []types.Damage{{Value: dmg, Type: types.DMG_MAGICAL}},
					CanDodge: false,
				},
			})
			return nil
		},
	}

	reimiT3Regen := types.SimpleSkill{
		Name:        "Źródło Many",
		Description: "Co 2 tury przywraca 1 MP.",
		Uuid:        reimiT3RegenUUID,
		Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_TURN},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			if turn := fight.GetTurnFor(owner.GetUUID()); turn > 0 && turn%2 == 0 {
				owner.RestoreMana(1)
			}
			return nil
		},
	}

	reimiT3 := types.SimpleSkill{
		Name:        "Wspólna Egida",
		Description: "Przekazuje wszystkim sojusznikom 25% twojego DEF i MR na 3 tury.",
		Uuid:        reimiT3UUID,
		Cost:        2,
		CD:          4,
		Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			defShare := max(5, utils.PercentOf(owner.GetStat(types.STAT_DEF), 25))
			mrShare := max(5, utils.PercentOf(owner.GetStat(types.STAT_MR), 25))
			for _, ally := range fight.GetAlliesFor(owner.GetUUID()) {
				if ally.GetCurrentHP() <= 0 || ally.GetUUID() == owner.GetUUID() {
					continue
				}
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: ally.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_STAT_INC,
						Value:    defShare,
						Duration: 3,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectStat{Stat: types.STAT_DEF},
					},
				})
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: ally.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_STAT_INC,
						Value:    mrShare,
						Duration: 3,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectStat{Stat: types.STAT_MR},
					},
				})
			}
			return nil
		},
	}

	reimiT4b := types.SimpleSkill{
		Name:        "Święte Uderzenie",
		Description: "Podstawowe ataki zadają dodatkowo 20% (AP + DEF + MR + AGL + Moc leczenia) jako obrażenia magiczne.",
		Uuid:        reimiT4bUUID,
		Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_ATTACK_BEFORE},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, _ types.FightInstance, _ any) any {
			pool := owner.GetStat(types.STAT_AP) +
				owner.GetStat(types.STAT_DEF) +
				owner.GetStat(types.STAT_MR) +
				owner.GetStat(types.STAT_AGL) +
				owner.GetStat(types.STAT_HEAL_POWER)
			bonus := utils.PercentOf(pool, 20)
			return types.AttackTriggerMeta{
				Effects: []types.DamagePartial{{Value: bonus, Type: types.DMG_MAGICAL}},
			}
		},
	}

	reimiT5 := types.SimpleSkill{
		Name:        "Strefa Spokoju",
		Description: "Anuluje wszystkie obrażenia w ciągu tury dla WSZYSTKICH jednostek i leczy każdą z nich o 10% maks. HP po turze.",
		Uuid:        reimiT5UUID,
		Cost:        4,
		CD:          5,
		Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			allEntities := append(fight.GetAlliesFor(owner.GetUUID()), fight.GetEnemiesFor(owner.GetUUID())...)
			for _, ent := range allEntities {
				if ent.GetCurrentHP() <= 0 {
					continue
				}
				targetEnt := ent
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: targetEnt.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_RESIST,
						Value:    100,
						Duration: 1,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectResist{All: true},
						OnExpire: func(_ types.Entity, _ types.FightInstance, _ types.ActionEffect) {
							if targetEnt.GetCurrentHP() > 0 {
								healAmt := max(10, utils.PercentOf(targetEnt.GetStat(types.STAT_HP), 10))
								targetEnt.Heal(healAmt)
							}
						},
					},
				})
			}
			return nil
		},
	}

	f.Tiers = []FuryTier{
		{
			Tier:   1,
			Name:   "Szept Ochrony",
			Stats:  map[types.Stat]int{types.STAT_HP: 50, types.STAT_HEAL_POWER: 10},
			Skills: []types.PlayerSkill{reimiT1},
		},
		{
			Tier:          2,
			Name:          "Więź Harmonii",
			Stats:         map[types.Stat]int{types.STAT_HP: 80, types.STAT_HEAL_POWER: 15},
			RequiredItems: map[string]int{"Rosa Wsparcia": 3, "Fragment Furii": 2},
			Variants: []FuryVariant{
				{
					Name:        "Wariant 2A: Zasłona Reimi",
					Description: "Aktyw: zmniejsza kolejne otrzymane obrażenia o 35%.",
					Skills:      []types.PlayerSkill{reimiT2a},
				},
				{
					Name:        "Wariant 2B: Ciernie Światła",
					Description: "Pasyw: odbija 25% DEF + 25% MR w atakującego wroga.",
					Skills:      []types.PlayerSkill{reimiT2b},
				},
			},
		},
		{
			Tier:          3,
			Name:          "Rezonans Światła",
			Stats:         map[types.Stat]int{types.STAT_AP: 35},
			RequiredItems: map[string]int{"Relikt Harmonii": 1, "Rosa Wsparcia": 4},
			Skills:        []types.PlayerSkill{reimiT3, reimiT3Regen},
		},
		{
			Tier:          4,
			Name:          "Aegis",
			Stats:         map[types.Stat]int{types.STAT_DEF: 30, types.STAT_MR: 30},
			RequiredItems: map[string]int{"Relikt Harmonii": 2, "Fragment Furii": 5},
			Variants: []FuryVariant{
				{
					Name:              "Wariant 4A: Czyste Wsparcie",
					Description:       "Blokuje zwykły atak. +5 Max MP i +50% mocy leczenia/umiejętności (koszty/kary też 1.5x).",
					Stats:             map[types.Stat]int{types.STAT_MANA: 5, types.STAT_HEAL_POWER: 50},
					BlocksBasicAttack: true,
					SkillPowerMult:    1.5,
				},
				{
					Name:           "Wariant 4B: Święty Cios",
					Description:    "Ataki zadają +20% (AP+DEF+MR+AGL+Heal) dmg, ale moc umiejętności wynosi 0.75x.",
					Stats:          map[types.Stat]int{types.STAT_HEAL_POWER: -25},
					Skills:         []types.PlayerSkill{reimiT4b},
					SkillPowerMult: 0.75,
				},
			},
		},
		{
			Tier:          5,
			Name:          "Pełna Forma: Błogosławieństwo Reimi",
			Stats:         map[types.Stat]int{types.STAT_DEF: 45, types.STAT_MR: 45, types.STAT_HP: 200},
			RequiredItems: map[string]int{"Relikt Harmonii": 3, "Rosa Wsparcia": 8},
			Skills:        []types.PlayerSkill{reimiT5},
		},
	}
	return f
}

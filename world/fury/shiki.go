package fury

import (
	"sao/types"
	"sao/utils"

	"github.com/google/uuid"
)

var (
	shikiT1UUID  = uuid.MustParse("10000000-0000-0000-0000-000000000101")
	shikiT2aUUID = uuid.MustParse("10000000-0000-0000-0000-000000000102")
	shikiT2bUUID = uuid.MustParse("10000000-0000-0000-0000-000000000103")
	shikiT3UUID  = uuid.MustParse("10000000-0000-0000-0000-000000000104")
	shikiT4aUUID = uuid.MustParse("10000000-0000-0000-0000-000000000105")
	shikiT4bUUID = uuid.MustParse("10000000-0000-0000-0000-000000000106")
	shikiT5UUID  = uuid.MustParse("10000000-0000-0000-0000-000000000107")
)

func NewShikiIka(master *uuid.UUID) *Fury {
	f := &Fury{
		ID:               "shiki_ika",
		Name:             "Shiki Ika",
		Order:            "Zakon Khazin",
		Class:            "Atak",
		Description:      "Bezwzględna zabójczyni płomienia (miecz długi). Hybryda AD/AP z przebiciem i spaleniem.",
		Master:           master,
		CurrentTier:      1,
		SelectedVariants: make(map[int]int),
		Cooldowns:        make(map[uuid.UUID]int),
		XP:               FuryXP{LVL: 1, XP: 0},
		LvlStats: func(lvl int, tier int) map[types.Stat]int {
			return map[types.Stat]int{
				types.STAT_AD: lvl * (2 + tier),
				types.STAT_AP: lvl * (2 + tier),
				types.STAT_HP: lvl * 8,
			}
		},
	}

	shikiT1 := types.SimpleSkill{
		Name:        "Piętno Płomienia",
		Description: "Zadaje 35 + 40% AD + 30% AP (fiz./mag.) i zmniejsza leczenie celu o 30% na 2 tury.",
		Uuid:        shikiT1UUID,
		Cost:        2,
		CD:          2,
		Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
		ExecuteFunc: func(owner types.PlayerEntity, target types.Entity, fight types.FightInstance, _ any) any {
			if target == nil {
				return nil
			}
			total := 35 + utils.PercentOf(owner.GetStat(types.STAT_AD), 40) + utils.PercentOf(owner.GetStat(types.STAT_AP), 30)
			half := total / 2
			fight.HandleAction(types.Action{
				Event:  types.ACTION_DMG,
				Source: owner.GetUUID(),
				Target: target.GetUUID(),
				Meta: types.ActionDamage{
					Damage: []types.Damage{
						{Value: half, Type: types.DMG_PHYSICAL},
						{Value: total - half, Type: types.DMG_MAGICAL},
					},
					CanDodge: true,
				},
			})
			for _, st := range []types.Stat{types.STAT_HEAL_SELF, types.STAT_HEAL_POWER} {
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: target.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_STAT_DEC,
						Value:    30,
						Duration: 2,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectStat{Stat: st, IsPercent: false},
					},
				})
			}
			return nil
		},
	}

	shikiT2a := types.SimpleSkill{
		Name:        "Żar Pola Bitwy",
		Description: "Na wejściu do walki i co 3 tury podpala wszystkich wrogów za 2% ich maks. HP na 2 tury.",
		Uuid:        shikiT2aUUID,
		Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_TURN},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			turn := fight.GetTurnFor(owner.GetUUID())
			if turn != 1 && turn%3 != 0 {
				return nil
			}
			for _, enemy := range fight.GetEnemiesFor(owner.GetUUID()) {
				if enemy.GetCurrentHP() <= 0 {
					continue
				}
				dmg := max(5, utils.PercentOf(enemy.GetStat(types.STAT_HP), 2))
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: enemy.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_DOT,
						Duration: 2,
						Uuid:     uuid.New(),
						Meta: types.ActionDamage{
							Damage:   []types.Damage{{Value: dmg, Type: types.DMG_MAGICAL}},
							CanDodge: false,
						},
					},
				})
			}
			return nil
		},
	}

	shikiT2b := types.SimpleSkill{
		Name:        "Hart w Tłumie",
		Description: "Co turę zyskujesz +10 DEF i +10 MR za każdego żywego przeciwnika.",
		Uuid:        shikiT2bUUID,
		Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_TURN},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			alive := 0
			for _, enemy := range fight.GetEnemiesFor(owner.GetUUID()) {
				if enemy.GetCurrentHP() > 0 {
					alive++
				}
			}
			if alive == 0 {
				return nil
			}
			bonus := alive * 10
			for _, st := range []types.Stat{types.STAT_DEF, types.STAT_MR} {
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: owner.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_STAT_INC,
						Value:    bonus,
						Duration: 1,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectStat{Stat: st, IsPercent: false},
					},
				})
			}
			return nil
		},
	}

	shikiT3 := types.SimpleSkill{
		Name:        "Aura Khazin",
		Description: "Zwiększa AD, AP i SPD całej drużyny o 15% na 2 tury.",
		Uuid:        shikiT3UUID,
		Cost:        3,
		CD:          4,
		Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			for _, ally := range fight.GetAlliesFor(owner.GetUUID()) {
				if ally.GetCurrentHP() <= 0 {
					continue
				}
				for _, st := range []types.Stat{types.STAT_AD, types.STAT_AP, types.STAT_SPD} {
					fight.HandleAction(types.Action{
						Event:  types.ACTION_EFFECT,
						Source: owner.GetUUID(),
						Target: ally.GetUUID(),
						Meta: types.ActionEffect{
							Effect:   types.EFFECT_STAT_INC,
							Value:    15,
							Duration: 2,
							Uuid:     uuid.New(),
							Meta:     types.ActionEffectStat{Stat: st, IsPercent: true},
						},
					})
				}
			}
			return nil
		},
	}

	shikiT4a := types.SimpleSkill{
		Name:        "Rozpalenie Słabości",
		Description: "Przez 2 tury wszyscy wrogowie otrzymują o 15% więcej obrażeń.",
		Uuid:        shikiT4aUUID,
		Cost:        2,
		CD:          4,
		Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			for _, enemy := range fight.GetEnemiesFor(owner.GetUUID()) {
				if enemy.GetCurrentHP() <= 0 {
					continue
				}
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: enemy.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_RESIST,
						Value:    -15,
						Duration: 2,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectResist{All: true},
					},
				})
			}
			return nil
		},
	}

	shikiT4b := types.SimpleSkill{
		Name:        "Ofiara Stali",
		Description: "Pasywnie tracisz 30% DEF i MR, w zamian zyskujesz +25% AD i AP.",
		Uuid:        shikiT4bUUID,
		Trigger:     types.Trigger{Type: types.TRIGGER_PASSIVE, Event: types.TRIGGER_TURN},
		ExecuteFunc: func(owner types.PlayerEntity, _ types.Entity, fight types.FightInstance, _ any) any {
			for _, st := range []types.Stat{types.STAT_DEF, types.STAT_MR} {
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: owner.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_STAT_DEC,
						Value:    30,
						Duration: 1,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectStat{Stat: st, IsPercent: true},
					},
				})
			}
			for _, st := range []types.Stat{types.STAT_AD, types.STAT_AP} {
				fight.HandleAction(types.Action{
					Event:  types.ACTION_EFFECT,
					Source: owner.GetUUID(),
					Target: owner.GetUUID(),
					Meta: types.ActionEffect{
						Effect:   types.EFFECT_STAT_INC,
						Value:    25,
						Duration: 1,
						Uuid:     uuid.New(),
						Meta:     types.ActionEffectStat{Stat: st, IsPercent: true},
					},
				})
			}
			return nil
		},
	}

	shikiT5 := types.SimpleSkill{
		Name:        "Wieczny Płomień",
		Description: "Podpala wroga na 3 tury za 60 + 35% AP (+stały bonus). Jeśli spalenie zabije cel, bonus rośnie na stałe o +3 (max +60).",
		Uuid:        shikiT5UUID,
		Cost:        3,
		CD:          4,
		Trigger:     types.Trigger{Type: types.TRIGGER_ACTIVE, Target: &types.TargetTrigger{Target: types.TARGET_ENEMY, MaxTargets: 1}},
		ExecuteFunc: func(owner types.PlayerEntity, target types.Entity, fight types.FightInstance, _ any) any {
			if target == nil {
				return nil
			}
			dmg := 60 + utils.PercentOf(owner.GetStat(types.STAT_AP), 35) + f.BonusBurn
			fight.HandleAction(types.Action{
				Event:  types.ACTION_EFFECT,
				Source: owner.GetUUID(),
				Target: target.GetUUID(),
				Meta: types.ActionEffect{
					Effect:   types.EFFECT_DOT,
					Duration: 3,
					Uuid:     uuid.New(),
					Meta: types.ActionDamage{
						Damage:   []types.Damage{{Value: dmg, Type: types.DMG_MAGICAL}},
						CanDodge: false,
					},
					OnExpire: func(_ types.Entity, _ types.FightInstance, _ types.ActionEffect) {
						if target.GetCurrentHP() <= 0 && f.BonusBurn < 60 {
							f.BonusBurn = min(60, f.BonusBurn+3)
						}
					},
				},
			})
			return nil
		},
	}

	f.Tiers = []FuryTier{
		{
			Tier:   1,
			Name:   "Przebudzenie Płomienia",
			Stats:  map[types.Stat]int{types.STAT_AD: 15, types.STAT_AP: 15, types.STAT_HP: 40},
			Skills: []types.PlayerSkill{shikiT1},
		},
		{
			Tier:          2,
			Name:          "Więź Żaru",
			Stats:         map[types.Stat]int{types.STAT_AD: 25, types.STAT_AP: 25, types.STAT_HP: 60},
			RequiredItems: map[string]int{"Esencja Ataku": 3, "Fragment Furii": 2},
			Variants: []FuryVariant{
				{
					Name:        "Wariant 2A: Żar Pola Bitwy",
					Description: "Na wejściu i co 3 tury pali wszystkich wrogów za 2% maks. HP.",
					Skills:      []types.PlayerSkill{shikiT2a},
				},
				{
					Name:        "Wariant 2B: Hart w Tłumie",
					Description: "Zyskujesz +10 DEF i +10 MR za każdego żywego przeciwnika.",
					Skills:      []types.PlayerSkill{shikiT2b},
				},
			},
		},
		{
			Tier:          3,
			Name:          "Rezonans Khazin",
			Stats:         map[types.Stat]int{types.STAT_LETHAL: 15, types.STAT_MAGIC_PEN: 15},
			RequiredItems: map[string]int{"Pieczęć Zakonu Khazin": 1, "Esencja Ataku": 4},
			Skills:        []types.PlayerSkill{shikiT3},
		},
		{
			Tier:          4,
			Name:          "Popiół i Stal",
			Stats:         map[types.Stat]int{types.STAT_LETHAL_PERCENT: 10, types.STAT_MAGIC_PEN_PERCENT: 10},
			RequiredItems: map[string]int{"Pieczęć Zakonu Khazin": 2, "Fragment Furii": 5},
			Variants: []FuryVariant{
				{
					Name:        "Wariant 4A: Rozpalenie Słabości",
					Description: "Aktyw: wrogowie otrzymują +15% obrażeń przez 2 tury.",
					Skills:      []types.PlayerSkill{shikiT4a},
				},
				{
					Name:        "Wariant 4B: Ofiara Stali",
					Description: "Pasyw: tracisz 30% DEF/MR, zyskujesz +25% AD/AP.",
					Skills:      []types.PlayerSkill{shikiT4b},
				},
			},
		},
		{
			Tier:          5,
			Name:          "Pełna Forma: Szkarłatne Ostrze",
			Stats:         map[types.Stat]int{types.STAT_LETHAL_PERCENT: 15, types.STAT_MAGIC_PEN_PERCENT: 15, types.STAT_AD: 40, types.STAT_AP: 40},
			RequiredItems: map[string]int{"Pieczęć Zakonu Khazin": 3, "Esencja Ataku": 8},
			Skills:        []types.PlayerSkill{shikiT5},
		},
	}
	return f
}

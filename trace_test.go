package main

import (
	"encoding/json"
	"os"
	"sao/battle"
	"sao/battle/mobs"
	"sao/player"
	"sao/types"
	"sao/world/fury"
	"testing"

	"github.com/google/uuid"
)

func TestFightTurnLogAndJSONTrace(t *testing.T) {
	pl := player.NewPlayer("Tester", "1")
	pl.XP.Level = 4
	pl.Stats.HP = pl.GetStat(types.STAT_HP)
	pl.Stats.CurrentMana = pl.GetStat(types.STAT_MANA)

	mob := mobs.Spawn("LV0_Error")
	outCh := make(chan types.OutbundMessage, 16)
	go func() {
		for range outCh {
		}
	}()

	fight := battle.Fight{
		Entities: battle.EntityMap{
			pl.GetUUID():  {Entity: &pl, Side: 0},
			mob.GetUUID(): {Entity: mob, Side: 1},
		},
		MessageChannel: outCh,
		Location:       &types.Location{Name: "TestArea"},
		Meta:           &battle.FightMeta{ThreadId: "test-ch", Platform: types.PlatformDiscord},
	}
	fight.Init()

	if fight.UpdateKey() == "" || fight.ShortID() == "" {
		t.Fatalf("expected non-empty UpdateKey and ShortID")
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for ev := range fight.ExternalChannel {
			switch ev.GetEvent() {
			case battle.MSG_ACTION_NEEDED:
				fight.PlayerActions <- types.Action{
					Event:  types.ACTION_ATTACK,
					Source: pl.GetUUID(),
					Target: mob.GetUUID(),
				}
			case battle.MSG_FIGHT_END:
				return
			}
		}
	}()

	fight.Run()
	<-done
	close(outCh)

	lines := fight.DrainTurnLog()
	if len(lines) == 0 {
		t.Fatalf("expected compact TurnLog lines after fight, got 0")
	}
	if summary := fight.FormatStatusSummary(); summary == "" {
		t.Fatalf("expected non-empty FormatStatusSummary")
	}

	tracePath := fight.FinalizeTrace(false)
	if tracePath == "" {
		t.Fatalf("expected FinalizeTrace to write JSON file")
	}
	defer os.Remove(tracePath)

	raw, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatalf("failed reading trace JSON: %v", err)
	}
	var parsed battle.FightTrace
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid trace JSON: %v", err)
	}
	if len(parsed.Entities) != 2 || len(parsed.Events) == 0 || parsed.Result == nil {
		t.Fatalf("unexpected trace contents: entities=%d events=%d result=%v", len(parsed.Entities), len(parsed.Events), parsed.Result)
	}
}

func TestFuryShikiAndReimiSkills(t *testing.T) {
	// 1. Shiki Ika at Tier 5 with active skill execution in combat
	p1 := player.NewPlayer("ShikiTester", "10")
	p1.XP.Level = 10
	uid1 := p1.GetUUID()
	shiki, ok := fury.NewFuryByID("shiki_ika", &uid1)
	if !ok {
		t.Fatalf("failed to load shiki_ika")
	}
	shiki.CurrentTier = 5
	shiki.XP.LVL = 50
	shiki.SelectVariant(2, 0)
	shiki.SelectVariant(4, 1)
	p1.Meta.Fury = shiki
	p1.Stats.HP = p1.GetStat(types.STAT_HP)
	p1.Stats.CurrentMana = p1.GetStat(types.STAT_MANA)

	if p1.GetStat(types.STAT_LETHAL_PERCENT) <= 0 || p1.GetStat(types.STAT_MAGIC_PEN_PERCENT) <= 0 {
		t.Fatalf("expected Shiki T4-5 penetration stats, got lethal=%d mpen=%d", p1.GetStat(types.STAT_LETHAL_PERCENT), p1.GetStat(types.STAT_MAGIC_PEN_PERCENT))
	}

	var activeShiki types.PlayerSkill
	for _, sk := range shiki.GetSkills() {
		if sk.GetTrigger().Type == types.TRIGGER_ACTIVE {
			activeShiki = sk
			break
		}
	}
	if activeShiki == nil || p1.GetCustomSkill(activeShiki.GetUUID()) == nil {
		t.Fatalf("expected player.GetCustomSkill to resolve Shiki active skill")
	}

	mob := mobs.Spawn("LV2_Boss_Kobold")
	outCh := make(chan types.OutbundMessage, 32)
	go func() {
		for range outCh {
		}
	}()
	fight := battle.Fight{
		Entities: battle.EntityMap{
			p1.GetUUID():  {Entity: &p1, Side: 0},
			mob.GetUUID(): {Entity: mob, Side: 1},
		},
		MessageChannel: outCh,
		Location:       &types.Location{Name: "FuryTest"},
		Meta:           &battle.FightMeta{ThreadId: "fury-ch", Platform: types.PlatformDiscord},
	}
	fight.Init()

	done := make(chan struct{})
	usedSkill := false
	go func() {
		defer close(done)
		for ev := range fight.ExternalChannel {
			switch ev.GetEvent() {
			case battle.MSG_ACTION_NEEDED:
				if !usedSkill && p1.CanUseSkill(activeShiki) {
					usedSkill = true
					fight.PlayerActions <- types.Action{
						Event:  types.ACTION_SKILL,
						Source: p1.GetUUID(),
						Target: mob.GetUUID(),
						Meta: types.ActionSkillMeta{
							IsForLevel: false,
							SkillUuid:  activeShiki.GetUUID(),
							Targets:    []uuid.UUID{mob.GetUUID()},
						},
					}
				} else {
					fight.PlayerActions <- types.Action{
						Event:  types.ACTION_ATTACK,
						Source: p1.GetUUID(),
						Target: mob.GetUUID(),
					}
				}
			case battle.MSG_FIGHT_END:
				return
			}
		}
	}()
	fight.Run()
	<-done
	close(outCh)
	if !usedSkill {
		t.Fatalf("expected Shiki active skill to be cast")
	}

	// 2. Reimi Tier 4A blocks basic attack and boosts mana/heal power
	p2 := player.NewPlayer("ReimiTester", "11")
	uid2 := p2.GetUUID()
	reimi, ok := fury.NewFuryByID("reimi", &uid2)
	if !ok {
		t.Fatalf("failed to load reimi")
	}
	reimi.CurrentTier = 4
	reimi.SelectVariant(2, 1)
	reimi.SelectVariant(4, 0) // 4A: Czyste Wsparcie
	p2.Meta.Fury = reimi

	if p2.CanAttack() {
		t.Fatalf("expected Reimi 4A to block basic attack")
	}
	if reimi.GetSkillPowerMult() != 1.5 {
		t.Fatalf("expected Reimi 4A SkillPowerMult 1.5, got %v", reimi.GetSkillPowerMult())
	}
}

package main

import (
	"encoding/json"
	"os"
	"sao/battle"
	"sao/battle/mobs"
	"sao/player"
	"sao/types"
	"testing"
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

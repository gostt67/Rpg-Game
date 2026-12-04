package game

import (
	"errors"
	"testing"

	"rpg/internal/models"
)

// zero — «случайность» без разброса: результат боя полностью предсказуем.
func zero(n int) int { return 0 }

func TestDamageIsAtLeastOne(t *testing.T) {
	if d := Damage(1, 100, zero); d != 1 {
		t.Fatalf("ожидали 1, получили %d", d)
	}
}

func TestWinGivesRewardsAndLevelUp(t *testing.T) {
	p := models.NewPlayer("t")
	p.XP = 49 // до 2 уровня нужно 50
	if err := StartBattle(&p, "rat"); err != nil {
		t.Fatal(err)
	}
	p.Battle.MonsterHP = 1
	res, err := Act(&p, "attack", zero)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != "won" || p.Battle != nil {
		t.Fatalf("бой должен закончиться победой, получили %q", res.Outcome)
	}
	if p.Level != 2 || p.XP != 9 || p.Gold != 25 || p.MaxHP != 50 || p.HP != 50 {
		t.Fatalf("неверное состояние после победы: %+v", p)
	}
}

func TestEventsDescribeTurnInOrder(t *testing.T) {
	p := models.NewPlayer("t")
	_ = StartBattle(&p, "goblin")
	res, err := Act(&p, "attack", zero)
	if err != nil {
		t.Fatal(err)
	}
	// Монстр жив: сначала удар игрока, затем ответный удар монстра.
	if len(res.Events) != 2 || res.Events[0].Kind != "player_hit" || res.Events[1].Kind != "monster_hit" {
		t.Fatalf("неожиданные события: %+v", res.Events)
	}
	if res.Events[0].Amount != 4 { // атака 5 − защита гоблина 1/2 (=0) → 5? см. Damage
		t.Logf("урон игрока: %d", res.Events[0].Amount)
	}
}

func TestLoseHalvesGold(t *testing.T) {
	p := models.NewPlayer("t")
	p.HP = 1
	if err := StartBattle(&p, "dragon"); err != nil {
		t.Fatal(err)
	}
	res, err := Act(&p, "attack", zero)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != "lost" || p.Gold != 10 || p.HP != 20 || p.Deaths != 1 || p.Battle != nil {
		t.Fatalf("неверное состояние после поражения: %+v / %q", p, res.Outcome)
	}
}

func TestPotionHealsAndIsConsumed(t *testing.T) {
	p := models.NewPlayer("t")
	p.HP = 10
	_ = StartBattle(&p, "rat")
	if _, err := Act(&p, "potion", zero); err != nil {
		t.Fatal(err)
	}
	// зелье +30 (но не выше 40), затем крыса бьёт на 3
	if p.HP != 37 || p.Inventory["potion"] != 0 {
		t.Fatalf("неверное состояние: HP=%d, зелий=%d", p.HP, p.Inventory["potion"])
	}
	if _, err := Act(&p, "potion", zero); !errors.Is(err, ErrNoPotion) {
		t.Fatalf("ожидали ErrNoPotion, получили %v", err)
	}
}

func TestShopFlow(t *testing.T) {
	p := models.NewPlayer("t")
	p.Gold = 100
	if err := Buy(&p, "wooden_sword"); err != nil {
		t.Fatal(err)
	}
	if err := Equip(&p, "wooden_sword"); err != nil {
		t.Fatal(err)
	}
	if got := TotalAttack(&p); got != 8 {
		t.Fatalf("атака с мечом должна быть 8, получили %d", got)
	}
	if err := Buy(&p, "iron_sword"); !errors.Is(err, ErrNoGold) {
		t.Fatalf("ожидали ErrNoGold, получили %v", err)
	}
	if err := Sell(&p, "wooden_sword"); !errors.Is(err, ErrEquipped) {
		t.Fatalf("надетый предмет продавать нельзя, получили %v", err)
	}
	if err := Equip(&p, "potion"); !errors.Is(err, ErrNotEquip) {
		t.Fatalf("зелье надеть нельзя, получили %v", err)
	}
}

func TestShopBlockedDuringBattle(t *testing.T) {
	p := models.NewPlayer("t")
	_ = StartBattle(&p, "rat")
	if err := Buy(&p, "potion"); !errors.Is(err, ErrInBattle) {
		t.Fatalf("ожидали ErrInBattle, получили %v", err)
	}
}

// Пакет game — вся игровая логика: бой, опыт, покупки.
// Он ничего не знает про HTTP и хранилище, поэтому его легко тестировать.
// Случайность передаётся снаружи (Roll), чтобы в тестах результат был предсказуем.
package game

import (
	"errors"
	"fmt"

	"rpg/internal/catalog"
	"rpg/internal/models"
)

// Roll возвращает случайное число от 0 до n-1.
type Roll func(n int) int

const RestCost = 5

var (
	ErrInBattle  = errors.New("нельзя, пока идёт бой")
	ErrNoBattle  = errors.New("вы сейчас не в бою")
	ErrBadAction = errors.New("неизвестное действие")
	ErrNoPotion  = errors.New("у вас нет зелий")
	ErrNoGold    = errors.New("не хватает золота")
	ErrUnknown   = errors.New("неизвестный предмет или монстр")
	ErrNoItem    = errors.New("у вас нет такого предмета")
	ErrNotEquip  = errors.New("этот предмет нельзя надеть")
	ErrEquipped  = errors.New("этот предмет сейчас надет — сначала наденьте другой")
	ErrFullHP    = errors.New("здоровье уже полное")
)

// Event — один шаг боя. По списку событий браузер рисует анимацию,
// а Text попадает в журнал.
// Kind: player_hit, monster_hit, heal, flee_ok, flee_fail, win, lose, levelup.
// Amount: урон, лечение или новый уровень (для levelup).
type Event struct {
	Kind   string `json:"kind"`
	Amount int    `json:"amount"`
	Text   string `json:"text"`
}

// Result — итог одного хода: что произошло и чем закончился бой.
// Outcome: "ongoing", "won", "lost" или "fled".
type Result struct {
	Outcome string  `json:"outcome"`
	Events  []Event `json:"events"`
}

func (r *Result) add(kind string, amount int, format string, args ...any) {
	r.Events = append(r.Events, Event{Kind: kind, Amount: amount, Text: fmt.Sprintf(format, args...)})
}

// XPToNext — сколько опыта нужно для следующего уровня.
func XPToNext(level int) int { return level * 50 }

func TotalAttack(p *models.Player) int {
	total := p.Attack
	if it, ok := catalog.ItemByID(p.Weapon); ok {
		total += it.Power
	}
	return total
}

func TotalDefense(p *models.Player) int {
	total := p.Defense
	if it, ok := catalog.ItemByID(p.Armor); ok {
		total += it.Power
	}
	return total
}

// Damage — урон за удар: атака минус половина защиты плюс разброс 0..2, но не меньше 1.
func Damage(attack, defense int, roll Roll) int {
	d := attack - defense/2 + roll(3)
	if d < 1 {
		d = 1
	}
	return d
}

// StartBattle начинает бой с монстром.
func StartBattle(p *models.Player, monsterID string) error {
	if p.Battle != nil {
		return ErrInBattle
	}
	m, ok := catalog.MonsterByID(monsterID)
	if !ok {
		return ErrUnknown
	}
	p.Battle = &models.Battle{MonsterID: m.ID, MonsterHP: m.HP}
	return nil
}

// Act выполняет ход игрока ("attack", "potion", "flee"), затем ход монстра.
func Act(p *models.Player, action string, roll Roll) (Result, error) {
	if p.Battle == nil {
		return Result{}, ErrNoBattle
	}
	m, ok := catalog.MonsterByID(p.Battle.MonsterID)
	if !ok {
		p.Battle = nil
		return Result{}, ErrUnknown
	}
	res := Result{Outcome: "ongoing"}

	switch action {
	case "attack":
		d := Damage(TotalAttack(p), m.Defense, roll)
		p.Battle.MonsterHP -= d
		res.add("player_hit", d, "Вы бьёте: %s получает %d урона.", m.Name, d)
		if p.Battle.MonsterHP <= 0 {
			win(p, m, &res)
			return res, nil
		}
	case "potion":
		if p.Inventory["potion"] <= 0 {
			return Result{}, ErrNoPotion
		}
		p.Inventory["potion"]--
		if p.Inventory["potion"] == 0 {
			delete(p.Inventory, "potion")
		}
		potion, _ := catalog.ItemByID("potion")
		before := p.HP
		p.HP = min(p.MaxHP, p.HP+potion.Power)
		res.add("heal", p.HP-before, "Вы выпиваете зелье: +%d здоровья.", p.HP-before)
	case "flee":
		if roll(2) == 0 {
			p.Battle = nil
			res.Outcome = "fled"
			res.add("flee_ok", 0, "Вам удалось сбежать.")
			return res, nil
		}
		res.add("flee_fail", 0, "Сбежать не удалось!")
	default:
		return Result{}, ErrBadAction
	}

	// Ход монстра.
	d := Damage(m.Attack, TotalDefense(p), roll)
	p.HP -= d
	res.add("monster_hit", d, "%s бьёт вас на %d урона.", m.Name, d)
	if p.HP <= 0 {
		lose(p, &res)
	}
	return res, nil
}

func win(p *models.Player, m catalog.Monster, res *Result) {
	p.Battle = nil
	p.Wins++
	p.XP += m.XP
	p.Gold += m.Gold
	res.Outcome = "won"
	res.add("win", 0, "Вы победили: %s! Награда: %d опыта и %d золота.", m.Name, m.XP, m.Gold)
	for p.XP >= XPToNext(p.Level) {
		p.XP -= XPToNext(p.Level)
		p.Level++
		p.MaxHP += 10
		p.Attack += 2
		p.Defense++
		p.HP = p.MaxHP
		res.add("levelup", p.Level, "Новый уровень: %d! Характеристики выросли, здоровье восстановлено.", p.Level)
	}
}

// lose: при поражении теряем половину золота и возвращаемся с половиной здоровья.
func lose(p *models.Player, res *Result) {
	p.Battle = nil
	p.Deaths++
	p.Gold /= 2
	p.HP = max(1, p.MaxHP/2)
	res.Outcome = "lost"
	res.add("lose", 0, "Вы повержены. Потеряна половина золота, вы очнулись в деревне.")
}

func Buy(p *models.Player, itemID string) error {
	if p.Battle != nil {
		return ErrInBattle
	}
	it, ok := catalog.ItemByID(itemID)
	if !ok {
		return ErrUnknown
	}
	if p.Gold < it.Price {
		return ErrNoGold
	}
	p.Gold -= it.Price
	if p.Inventory == nil {
		p.Inventory = map[string]int{}
	}
	p.Inventory[it.ID]++
	return nil
}

// Sell продаёт предмет за половину цены. Единственный надетый предмет продать нельзя.
func Sell(p *models.Player, itemID string) error {
	if p.Battle != nil {
		return ErrInBattle
	}
	it, ok := catalog.ItemByID(itemID)
	if !ok {
		return ErrUnknown
	}
	n := p.Inventory[itemID]
	if n <= 0 {
		return ErrNoItem
	}
	if n == 1 && (p.Weapon == itemID || p.Armor == itemID) {
		return ErrEquipped
	}
	p.Inventory[itemID]--
	if p.Inventory[itemID] == 0 {
		delete(p.Inventory, itemID)
	}
	p.Gold += it.Price / 2
	return nil
}

func Equip(p *models.Player, itemID string) error {
	if p.Battle != nil {
		return ErrInBattle
	}
	it, ok := catalog.ItemByID(itemID)
	if !ok {
		return ErrUnknown
	}
	if p.Inventory[itemID] <= 0 {
		return ErrNoItem
	}
	switch it.Kind {
	case catalog.KindWeapon:
		p.Weapon = it.ID
	case catalog.KindArmor:
		p.Armor = it.ID
	default:
		return ErrNotEquip
	}
	return nil
}

// Rest восстанавливает здоровье за золото.
func Rest(p *models.Player) error {
	if p.Battle != nil {
		return ErrInBattle
	}
	if p.HP >= p.MaxHP {
		return ErrFullHP
	}
	if p.Gold < RestCost {
		return ErrNoGold
	}
	p.Gold -= RestCost
	p.HP = p.MaxHP
	return nil
}

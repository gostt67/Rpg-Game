// Пакет catalog — справочник предметов и монстров. Баланс игры меняется только здесь.
package catalog

type ItemKind string

const (
	KindWeapon     ItemKind = "weapon"
	KindArmor      ItemKind = "armor"
	KindConsumable ItemKind = "consumable"
)

// Item — предмет магазина. Power: прибавка к атаке/защите или объём лечения.
type Item struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Kind  ItemKind `json:"kind"`
	Power int      `json:"power"`
	Price int      `json:"price"`
}

// Monster — противник.
type Monster struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	HP      int    `json:"hp"`
	Attack  int    `json:"attack"`
	Defense int    `json:"defense"`
	XP      int    `json:"xp"`
	Gold    int    `json:"gold"`
}

// Порядок в срезах — порядок показа в интерфейсе.
var Items = []Item{
	{"potion", "Зелье лечения", KindConsumable, 30, 15},
	{"wooden_sword", "Деревянный меч", KindWeapon, 3, 30},
	{"leather_armor", "Кожаная броня", KindArmor, 2, 40},
	{"iron_sword", "Железный меч", KindWeapon, 7, 120},
	{"chain_mail", "Кольчуга", KindArmor, 5, 150},
	{"plate_armor", "Латы", KindArmor, 10, 400},
	{"dragon_blade", "Клинок дракона", KindWeapon, 15, 500},
}

var Monsters = []Monster{
	{"rat", "Крыса", 12, 3, 0, 10, 5},
	{"goblin", "Гоблин", 25, 5, 1, 20, 12},
	{"wolf", "Волк", 35, 8, 2, 35, 20},
	{"orc", "Орк", 60, 12, 4, 70, 45},
	{"troll", "Тролль", 100, 16, 6, 140, 90},
	{"dragon", "Дракон", 200, 25, 10, 400, 300},
}

var (
	itemIndex    = map[string]Item{}
	monsterIndex = map[string]Monster{}
)

// Индексы строятся один раз при старте, чтобы поиск по id был O(1).
func init() {
	for _, it := range Items {
		itemIndex[it.ID] = it
	}
	for _, m := range Monsters {
		monsterIndex[m.ID] = m
	}
}

func ItemByID(id string) (Item, bool) {
	it, ok := itemIndex[id]
	return it, ok
}

func MonsterByID(id string) (Monster, bool) {
	m, ok := monsterIndex[id]
	return m, ok
}

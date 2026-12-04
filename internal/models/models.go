// Пакет models описывает данные игры. Здесь нет логики — только структуры.
package models

// Player — персонаж игрока. Сохраняется в хранилище целиком.
type Player struct {
	Username  string         `json:"username"`
	Level     int            `json:"level"`
	XP        int            `json:"xp"`
	Gold      int            `json:"gold"`
	HP        int            `json:"hp"`
	MaxHP     int            `json:"max_hp"`
	Attack    int            `json:"attack"`    // базовая атака без предметов
	Defense   int            `json:"defense"`   // базовая защита без предметов
	Inventory map[string]int `json:"inventory"` // id предмета -> количество
	Weapon    string         `json:"weapon"`    // id надетого оружия или ""
	Armor     string         `json:"armor"`     // id надетой брони или ""
	Wins      int            `json:"wins"`
	Deaths    int            `json:"deaths"`
	Battle    *Battle        `json:"battle,omitempty"` // nil, если игрок не в бою
}

// Battle — текущий бой. Хранится в самом игроке, поэтому бой переживает перезапуск сервера.
type Battle struct {
	MonsterID string `json:"monster_id"`
	MonsterHP int    `json:"monster_hp"`
}

// NewPlayer создаёт персонажа первого уровня с небольшим стартовым набором.
func NewPlayer(username string) Player {
	return Player{
		Username:  username,
		Level:     1,
		Gold:      20,
		HP:        40,
		MaxHP:     40,
		Attack:    5,
		Defense:   1,
		Inventory: map[string]int{"potion": 1},
	}
}

// Clone возвращает глубокую копию: map и указатель не должны делиться между копиями.
func (p Player) Clone() Player {
	inv := make(map[string]int, len(p.Inventory))
	for k, v := range p.Inventory {
		inv[k] = v
	}
	p.Inventory = inv
	if p.Battle != nil {
		b := *p.Battle
		p.Battle = &b
	}
	return p
}

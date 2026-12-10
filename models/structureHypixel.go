package models

type PlayerProfiles struct {
	Profile []Profiles `json:"profiles"`
}

type Profiles struct {
	MembersID map[string]MembersData `json:"members"`
	Cute_Name string                 `json:"cute_name"`
	Selected  bool                   `json:"selected"`
}

type MembersData struct {
	MembersData Dungeons `json:"dungeons"`
}

type Dungeons struct {
	RunsInfo Treasures `json:"treasures"`
}

type Treasures struct {
	Runs    []Run   `json:"runs"`
	Rewards []Chest `json:"chests"`
}

type Run struct {
	Type      string `json:"type"`
	RunID     string `json:"run_id"`
	TimeStamp int64  `json:"completion_ts"`
	TierID    string `json:"tier_id"` //kuudra

	DungeonType string `json:"dungeon_type"` //dungeons
	DungeonTier int    `json:"dungeon_tier"`
}

type Chest struct {
	RunID     string `json:"run_id"`
	ChestID   string `json:"chest_id"`   //kuudra
	ChestType string `json:"chest_type"` //kuudra

	TreasureType string `json:"treasure_type"` //dungeon
	Loots        Loot   `json:"rewards"`
	Paid         bool   `json:"paid"`
	Reroll       int    `json:"rerolls"`
}

type Loot struct {
	Drop []string `json:"rewards"`
	Rng  bool     `json:"rolled_rng_meter_randomly"`
}

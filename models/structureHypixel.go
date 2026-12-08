package models

type PlayerProfiles struct {
	Profile []Profiles `json:"profiles"`
}

type Profiles struct {
	MembersID []string `json:"members"`
	Cute_Name string   `json:"cute_name"`
	Selected  bool     `json:"selected"`
}

// type MembersID struct {
// }

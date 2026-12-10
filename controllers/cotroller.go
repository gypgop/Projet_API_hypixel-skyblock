package controllers

import (
	"fmt"
	"initial/api"
	"net/http"
	"strings"
	"time"
)

func SkyTrackPageHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("DEBUG: Requête reçue sur /menu")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		fmt.Println("DEBUG: Méthode non autorisée :", r.Method)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	playerName := strings.TrimSpace(r.URL.Query().Get("PlayerName"))

	if playerName == "" {
		fmt.Println("DEBUG: Paramètre PlayerName manquant ou vide")
		http.Error(w, "Veuillez indiquer un PlayerName", http.StatusBadRequest)
		return
	}

	PlayerUUID, PlayerSkin, playerName, err := api.GetPlayerUUID(playerName) // should be calling HypixelSkyblock APIs and hypixel API should call GetPlayerUUID

	fmt.Printf("\n----------------------\nUUID: %s\nSkin: %s\nerr: %v\n\n", PlayerUUID.UUID, PlayerSkin, err)
	fmt.Fprintf(w, "Joueur trouvé : %s\n", PlayerUUID.UUID)

	PlayerProfile, err := api.GetHypixelProfiles(PlayerUUID.UUID)

	for i := 0; i < len(PlayerProfile.MembersData.RunsInfo.Runs)-1; i++ {
		fmt.Fprintf(w, "%s\n", PlayerProfile.MembersData.RunsInfo.Runs[i].Type)
		if PlayerProfile.MembersData.RunsInfo.Runs[i].Type == "KUUDRA" {
			fmt.Fprintf(w, "--------\n%d\n", i)

			fmt.Fprintf(w, "%s\n", time.UnixMilli(PlayerProfile.MembersData.RunsInfo.Runs[i].TimeStamp).UTC())
			//time.UnixMilli(PlayerProfile.MembersData.RunsInfo.Runs[i].TimeStamp).UTC() //afficher le temps en date

		} else if PlayerProfile.MembersData.RunsInfo.Runs[i].Type == "DUNGEON" {
			fmt.Fprintf(w, "================\n%d\n", i)
			fmt.Fprintf(w, "%s\n", time.UnixMilli(PlayerProfile.MembersData.RunsInfo.Runs[i].TimeStamp).UTC())
			for j := 0; j < len(PlayerProfile.MembersData.RunsInfo.Rewards)-1; j++ {
				fmt.Fprintf(w, "\n%s\n", PlayerProfile.MembersData.RunsInfo.Rewards[j].TreasureType)
				for k := 0; k < len(PlayerProfile.MembersData.RunsInfo.Rewards[j].Loots.Drop)-1; k++ {
					fmt.Fprintf(w, "  > %s\n", PlayerProfile.MembersData.RunsInfo.Rewards[j].Loots.Drop[k])
				}
			}
		}
	}
}

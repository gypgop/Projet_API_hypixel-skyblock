package api

import (
	"encoding/json"
	"fmt"
	"initial/models"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func GetHypixelProfiles(PlayerUUID string) error {
	fmt.Printf("Enter GetHypixelProfiles\n")

	if err := godotenv.Load(); err != nil {
		log.Fatal("Erreur de chargement du fichier .env : ", err)
	}

	apiKey := os.Getenv("API_KEY")

	if apiKey == "" {
		apiKey = "DefaultKey"
	}

	var baseURL = "https://api.hypixel.net/v2/skyblock/profiles?uuid="

	endpoint := fmt.Sprintf("%s%s&key=%s", baseURL, PlayerUUID, apiKey)

	request, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		fmt.Printf("erreur, %v", err)
		return ErrPlayerNotFound
	}

	fmt.Printf("\nrequest Hypixel %v\n\n", request)

	response, err := client.Do(request)
	if err != nil {
		fmt.Printf("/!\\erreur, %v /!\\", err)
		return ErrPlayerNotFound
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return err
	}

	var PlayerProfiles models.PlayerProfiles

	err = json.NewDecoder(response.Body).Decode(&PlayerProfiles)
	if err != nil {
		fmt.Printf("/!\\ erreur, %v /!\\", err)
		return err
	}

	member, ok := PlayerProfiles.Profile[0].MembersID[PlayerUUID]
	if !ok {
		fmt.Printf("/!\\erreur, %v/!\\", err)
		return err
	}
	fmt.Printf("|%v|\n", member.MembersData.RunsInfo.Runs[0])

	return err
}

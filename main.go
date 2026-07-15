package main

import ( //toolkits
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// Define structures matching Missive's API response. M
type Team struct {
	Name      string   `json:"name"`
	Users     []string `json:"users"`
	Observers []string `json:"observers"`
}

type MissiveResponse struct {
	Teams []Team `json:"teams"`
}

func main() {
	// Missive secret token
	apiToken := os.Getenv("MISSIVE_API_TOKEN")

	// Missive Catchall ID
	const catchallUserID = "13fbfba4-d698-43f1-9456-f7aefb8bf53d"

	if apiToken == "" { //Stops running the code and warns you of you forgot to pass your token
		fmt.Println("Error: MISSIVE_API_TOKEN environment variable is not set.")
		return
	}

	// Using GET to retreive the data. Varified usigng the corect domain.
	req, err := http.NewRequest("GET", "https://public.missiveapp.com/v1/teams", nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}

	// Setting headers and Bearer Token authentication
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json") //Tells missive server to communicate in JSON

	// Send the request
	client := &http.Client{}    //Manage network connection
	resp, err := client.Do(req) //Sends request across the internet and holds resp
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close() //Drops the program when main() finishes running

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("API returned an error status: %s\n", resp.Status)
		return
	}

	// Takes raw response from text from missive servers and unfolds it into missiveresponse data
	var data MissiveResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { //Translator
		fmt.Printf("Error decoding JSON: %v\n", err)
		return
	}

	// Loops through every team
	fmt.Println("--- MISSIVE TEAM AUDIT REPORT ---")
	for _, team := range data.Teams {
		hasCatchall := false // Set has catchall as false to begin with

		// Look through members, if catchall ID matches, loop will break
		for _, userID := range team.Users {
			if userID == catchallUserID {
				hasCatchall = true
				break
			}
		}

		// If not found in members, look through observers
		if !hasCatchall {
			for _, userID := range team.Observers {
				if userID == catchallUserID {
					hasCatchall = true
					break
				}
			}
		}

		// Display results
		status := "❌ Has catchall: No"
		if hasCatchall {
			status = "✅ Has catchall: Yes"
		}
		fmt.Printf("Team: %-25s | %s\n", team.Name, status)
	}
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// Define structures matching Missive's API response templates
type Team struct {
	Name      string   `json:"name"`
	Users     []string `json:"users"`     // Array of member user IDs
	Observers []string `json:"observers"` // Array of observer user IDs
}

type MissiveResponse struct {
	Teams []Team `json:"teams"`
}

// Missive Catchall ID
const catchallUserID = "13fbfba4-d698-43f1-9456-f7aefb8bf53d"

// Embedded helper function to pull credentials securely from AWS SSM Parameter Store
func getParam(ctx context.Context, name string, secure bool) (string, error) {
	decrypt := aws.Bool(false)
	if secure {
		decrypt = aws.Bool(true)
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return "", err
	}

	ssmClient := ssm.NewFromConfig(cfg)
	k, err := ssmClient.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(name),
		WithDecryption: decrypt,
	})
	if err != nil {
		return "", err
	}
	return *k.Parameter.Value, nil
}
func Handler(ctx context.Context) (string, error) {

	ssmParamName := os.Getenv("MISSIVE_CATCHALL_KEY")
	if ssmParamName == "" {
		return "Error: MISSIVE_CATCHALL_KEY environment variable is not set.", nil
	}

	apiToken, err := getParam(ctx, ssmParamName, true)
	if err != nil {
		return "", fmt.Errorf("failed to retrieve token from SSM: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", "https://public.missiveapp.com/v1/teams", nil)
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	// Attach credentials onto the request envelope
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")

	// Fire up the network browser engine and send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API returned an error status: %s", resp.Status)
	}

	// Connect the translation engine to decode the incoming JSON stream
	var data MissiveResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("error decoding JSON: %w", err)
	}

	// Run Loop
	var report string
	report += "--- MISSIVE TEAM AUDIT REPORT ---\n"

	for _, team := range data.Teams {
		hasCatchall := false

		// Check members list
		for _, userID := range team.Users {
			if userID == catchallUserID {
				hasCatchall = true
				break
			}
		}

		// If not found in members, check observers list
		if !hasCatchall {
			for _, userID := range team.Observers {
				if userID == catchallUserID {
					hasCatchall = true
					break
				}
			}
		}

		status := "❌ Has catchall: No"
		if hasCatchall {
			status = "✅ Has catchall: Yes"
		}
		report += fmt.Sprintf("Team: %-25s | %s\n", team.Name, status)
	}

	fmt.Print(report)
	return report, nil
}

func main() {
	lambda.Start(Handler)
}

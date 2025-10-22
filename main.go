package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter GitHub username: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}
	username = strings.TrimSpace(username)
	if username == "" {
		fmt.Println("Empty username, exiting.")
		return
	}

	fmt.Printf("Fetching data for: %s\n", username)

	for i := 0; i < 3; i++ {
		time.Sleep(500 * time.Millisecond)
		fmt.Print(".")
	}
	fmt.Println()

	client := &http.Client{Timeout: 10 * time.Second}
	url := fmt.Sprintf("https://api.github.com/users/%s/events/public", username)

	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("HTTP error:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("GitHub API returned status %d\n", resp.StatusCode)
		return
	}

	var data []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}

	if len(data) == 0 {
		fmt.Println("No recent public activity found for", username)
		return
	}

	fmt.Printf("\nRecent GitHub activity for %s:\n\n", username)
	for i, event := range data {
		if i >= 5 {
			break
		}

		etype, _ := event["type"].(string)

		repoName := "unknown"
		if repoVal, ok := event["repo"].(map[string]interface{}); ok {
			if nameVal, ok := repoVal["name"].(string); ok {
				repoName = nameVal
			}
		}

		fmt.Println("-", etype, "on", repoName)
	}
}

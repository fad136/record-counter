package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

// Struct to decode the json response returned from
// Salesforce after requesting the query.
type QueryResponse struct {
	TotalSize int  `json:"totalSize"`
	Done      bool `json:"done"`
	Records   []struct {
		Count int `json:"expr0"`
	} `json:"records"`
}

func main() {
	// Get the object API name.
	if len(os.Args) < 2 {
		log.Fatal("No object api name provided")
	}
	objectName := os.Args[1]

	// Load variables from the .env file.
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error while loading .env file")
	}
	var (
		sfUrl      = os.Getenv("SF_INSTANCE_URL")
		sfToken    = os.Getenv("SF_ACCESS_TOKEN")
		apiVersion = os.Getenv("API_VERSION")
	)

	// Construct the request URL.
	soql := fmt.Sprintf("SELECT COUNT() FROM %s", objectName)
	baseUrl := fmt.Sprintf("%s/services/data/v%s/query", sfUrl, apiVersion)
	params := url.Values{}
	params.Add("q", soql)
	fullURL := baseUrl + "?" + params.Encode()

	// Construct the request object.
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		log.Fatal("Error while constructing the http request object")
	}
	req.Header.Add("Authorization", "Bearer "+sfToken)

	// Create the client and execute the request.
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error while performing the request")
	}
	defer resp.Body.Close()

	// Error status code handling.
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Fatalf("API request failed with status %s and error %s", resp.Status, string(bodyBytes))
	}

	// Decode the json response and get the record count.
	var result QueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatalf("Error while decoding the json response")
	}
	fmt.Printf("%s: %d records\n", objectName, result.TotalSize)
}

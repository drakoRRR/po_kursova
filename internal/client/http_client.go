package client

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func HTTPClientSearch(query string) error {
	resp, err := http.Get("http://localhost:8080/search?q=" + query)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	fmt.Println("HTTP Search:", result)
	return nil
}

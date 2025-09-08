package gameengine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"task2/userengine"
)

func sendPOSTRequest(url string, payload userengine.User) error {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error encoding JSON: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	fmt.Printf("Response status: %s\n", resp.Status)
	return nil
}

func SimulateUserSubmissions(url string, totalUsers int) {
	var wg sync.WaitGroup
	for i := 1; i <= totalUsers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			user := userengine.CollectUserAnswer(i)
			fmt.Println(user)
			err := sendPOSTRequest(url, user)
			if err != nil {
				fmt.Println("Error submitting answer:", err)
			}
		}(i)
	}
	wg.Wait()
}

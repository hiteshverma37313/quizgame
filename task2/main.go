package main

import (
	"fmt"
	"time"

	"task2/apiserver"
	"task2/gameengine"
)

func main() {
	go func() {
		if err := apiserver.RunServer(":8090"); err != nil {
			panic(err)
		}
	}()

	// Let the server start
	time.Sleep(time.Second)

	// Simulate 1000 users submitting answers
	gameengine.SimulateUserSubmissions("http://localhost:8090/submit", 1000)

	stored := apiserver.LoadStoredUser()
	if stored != nil {
		fmt.Println("Final stored user:", stored)
	} else {
		fmt.Println("No 'yes' answer received")
	}
}

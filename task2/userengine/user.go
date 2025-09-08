package userengine

import (
	"math/rand"
	"time"
)

type User struct {
	UserId int    `json:"user_id"`
	Answer string `json:"answer"`
}

func GenerateRandomDelay() int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(991) + 10
}

func GenerateRandomYesNoString() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	options := []string{"yes", "no"}
	return options[r.Intn(len(options))]
}

func CollectUserAnswer(userId int) User {
	time.Sleep(time.Duration(GenerateRandomDelay()) * time.Millisecond)
	return User{
		UserId: userId,
		Answer: GenerateRandomYesNoString(),
	}
}

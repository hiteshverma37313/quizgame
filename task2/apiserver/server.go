package apiserver

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"

	"task2/userengine"
)

var (
	storedUser atomic.Value
	once       sync.Once
)

func RunServer(addr string) error {
	r := gin.Default()
	r.POST("/submit", SubmitAnswer)
	return r.Run(addr)
}

func SubmitAnswer(c *gin.Context) {
	var user userengine.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if user.Answer == "yes" {
		once.Do(func() {
			storedUser.Store(&user)
			fmt.Println("Stored first 'yes' answer from user:", user)
		})
	} else {
		fmt.Println("Ignored user with answer no:", user)
	}

	fmt.Println("User::", user)
	c.JSON(http.StatusOK, gin.H{"status": "received"})
}

func LoadStoredUser() *userengine.User {
	stored := storedUser.Load()
	if stored != nil {
		return stored.(*userengine.User)
	}
	return nil
}

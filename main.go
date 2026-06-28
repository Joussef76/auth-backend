package main
import (
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)
func main(){
	r := gin.Default()
	r.Use(cors.New(cors.Config{
    AllowOrigins: []string{"*"},
    AllowMethods: []string{"GET", "POST", "OPTIONS"},
    AllowHeaders: []string{"Authorization", "Content-Type"},
}))
	initDB()
	r.POST("/register",register)
	r.POST("/login", login)
	r.GET("/profile",profile)
	r.GET("/ping", func(c *gin.Context){
		c.JSON(200, gin.H{
			"message": "pong",

		})
	})
	
r.Run(":8080")
	}

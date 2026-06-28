package main

import (

	"net/http"

	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	
	"golang.org/x/crypto/bcrypt"
)
var jwtSecret = []byte("secret_key")
func register(c *gin.Context) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error data"})
		return
	}
	if body.Username == "" || body.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Enter data"})
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "A problem occurred."})
		return
	}
	_, err = db.Exec("INSERT INTO users (username, password) VALUES (?, ?)", body.Username, string(hashed))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The name already exists."})
		return
	}
	
	c.JSON(http.StatusCreated, gin.H{"message": "Logged in successfully"})
}
func login(c *gin.Context){
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body);err !=nil{
		c.JSON(http.StatusBadRequest, gin.H{"error":"Error data"})
		return
	}
	if body.Username == "" || body.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error":"Enter data"})
		return
	}
	var stroredPassowrd string
	err := db.QueryRow("SELECT password FROM users WHERE username = ?", body.Username).Scan(&stroredPassowrd)
    if err != nil{
		c.JSON(http.StatusUnauthorized,gin.H{"error":"Incorrect username."})
		return
	}
    err = bcrypt.CompareHashAndPassword([]byte(stroredPassowrd), []byte(body.Password))
	if err != nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error":"Incorrect password"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username":body.Username,
		"exp": time.Now().Add(time.Hour *24).Unix(),
	})
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":"A problem arose"})
	}
    c.JSON(http.StatusOK, gin.H{"token":tokenString})
}
func profile(c *gin.Context){
	tokenString := c.GetHeader("Authorization")
	if tokenString == ""{
		c.JSON(http.StatusUnauthorized, gin.H{"error":"No token found"})
		return
	}
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error){
		return jwtSecret, nil
	})
	if err !=  nil || !token.Valid{
		c.JSON(http.StatusUnauthorized, gin.H{"error":"Invalid token"})
		return
	}
	claims := token.Claims.(jwt.MapClaims)
	c.JSON(http.StatusOK, gin.H{"username":claims["username"]})
}
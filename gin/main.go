package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

type User struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func getBooks(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello Gini",
	})
}

func fetchUser(c *gin.Context) {
	responseid := c.Param("username")
	fmt.Println("the response id is", responseid)
	res, err := findUserByemail(responseid)
	if err != nil {
		log.Fatal(err)
	}
	c.JSON(200, gin.H{
		"message": "Hello Gini",
		"user":    res,
	},
	)
}

func findUserByemail(email string) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

	defer cancel()
	collection := Connect()
	fmt.Println(email)
	filter := bson.M{"email": email}

	err := collection.FindOne(ctx, filter)

	if err != nil {
		fmt.Println("there is some error", err)
	}

	return &User{}, nil

}

func createBook(c *gin.Context) {
	var newUser User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("new user: %v", newUser)

	// url := "https://webhook.site/bf216836-64c8-4f37-b859-aa9911c43652"
	// insert function call to insertUser
	res, err := insertUser(newUser)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("the res is", res)

	bytedata, err := json.Marshal(newUser)
	fmt.Println("the bytedata is", string(bytedata))

	if err != nil {
		fmt.Println(err)
	}
	requestData, err := http.Post("https://webhook.site/bf216836-64c8-4f37-b859-aa9911c43652", "application/json", bytes.NewBuffer(bytedata))
	if err != nil {
		log.Fatal(err)
	}

	defer requestData.Body.Close()
	outputdata, err := io.ReadAll(requestData.Body)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("the output data is", string(outputdata))

	fmt.Printf("the type of request data is %T\n", requestData)
	fmt.Println("the value of request data is ", requestData)

	c.JSON(200, gin.H{
		"message": "User created successfully"})

}

func insertUser(user User) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	collection := Connect()
	fmt.Println("the collection is as", collection)
	res, err := collection.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}

	return res, nil

	// fmt.Println("the user is", res)

}

func Connect() *mongo.Collection {
	// Find .env
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file %S\n", err)
	}

	mongouri := os.Getenv("MONGO_URI")
	fmt.Println("the mongouri is", mongouri)
	// connect to the database
	clientOptions := options.Client().ApplyURI(mongouri)
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	// check the connection
	err = client.Ping(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	} else {
		fmt.Println(("Connected to mongodb"))
	}

	// create collection
	collection := client.Database("users").Collection("test")
	fmt.Println("the collection is", collection)
	fmt.Printf("The type of collection is %T\n", collection)

	return collection
}

// func getBooksByID(c *gin.Context) {

// }

func main() {
	r := gin.Default()
	r.GET("/user/:username", fetchUser)
	r.POST("/register", createBook)
	v1 := r.Group("/api/v1")
	{
		v1.GET("/books", getBooks)
		// v1.GET("books/:id", getBooksByID)
		// v1.POST("/books/:id", createBook)
	}

	fmt.Printf("the type of r is %T\n", r)
	r.Run()

}

// fmt.Println(r)
// r.GET("/hello", func(c *gin.Context) {
// 	fmt.Println(c)
// 	c.JSON(200, gin.H{
// 		"message": "Hello gini",
// 	})
// })
// r.Run() // listen and serve on 0.0.0.0:8080

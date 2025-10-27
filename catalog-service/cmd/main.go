package main

import (
	"encoding/json"
	"os"
	"sync"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Book struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Author string `json:"author"`
	Price float64 `json:"price"`
	Stock int `json:"stock"`
	Description string `json:"description,omitempty"`
}

var (
	books = map[string]Book{}
	mu sync.Mutex
	dataFile = "books.json"
)

func load() {
	mu.Lock()
	defer mu.Unlock()
	b, err := os.ReadFile(dataFile)
	if err != nil { return }
	json.Unmarshal(b, &books)
}

func save() error {
	mu.Lock()
	defer mu.Unlock()
	b, err := json.MarshalIndent(books, "", "  ")
	if err != nil { return err }
	return os.WriteFile(dataFile, b, 0644)
}

func main() {
	load()
	r := gin.Default()
	r.GET("/health", func(c *gin.Context){ c.JSON(200, gin.H{"status":"ok"})})

	r.POST("/api/books", func(c *gin.Context){
		var in Book
		if err := c.ShouldBindJSON(&in); err!=nil { c.JSON(400, gin.H{"error":"invalid"}); return }
		id := uuid.New().String()
		in.ID = id
		mu.Lock()
		books[id] = in
		mu.Unlock()
		save()
		c.JSON(201, in)
	})

	r.GET("/api/books", func(c *gin.Context){
		mu.Lock()
		defer mu.Unlock()
		list := make([]Book,0,len(books))
		for _,v := range books { list = append(list, v) }
		c.JSON(200, list)
	})

	r.GET("/api/books/:id", func(c *gin.Context){
		id := c.Param("id")
		mu.Lock()
		b, ok := books[id]
		mu.Unlock()
		if !ok { c.JSON(404, gin.H{"error":"not found"}); return }
		c.JSON(200, b)
	})

	r.PUT("/api/books/:id", func(c *gin.Context){
		id := c.Param("id")
		var in Book
		if err := c.ShouldBindJSON(&in); err!=nil { c.JSON(400, gin.H{"error":"invalid"}); return }
		mu.Lock()
		b, ok := books[id]
		if !ok { mu.Unlock(); c.JSON(404, gin.H{"error":"not found"}); return }
		if in.Title != "" { b.Title = in.Title }
		if in.Author != "" { b.Author = in.Author }
		if in.Price != 0 { b.Price = in.Price }
		if in.Stock != 0 { b.Stock = in.Stock }
		if in.Description != "" { b.Description = in.Description }
		books[id] = b
		mu.Unlock()
		save()
		c.JSON(200, b)
	})

	r.DELETE("/api/books/:id", func(c *gin.Context){
		id := c.Param("id")
		mu.Lock()
		_, ok := books[id]
		if ok { delete(books, id); save() }
		mu.Unlock()
		c.Status(204)
	})

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	r.Run(":" + port)
}

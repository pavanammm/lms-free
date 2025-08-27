package main

import (
  "context"
  "log"
  "net/http"
  "os"
  "time"

  "github.com/gin-gonic/gin"
  "github.com/joho/godotenv"
  "go.mongodb.org/mongo-driver/mongo"
  "go.mongodb.org/mongo-driver/mongo/options"
  "go.mongodb.org/mongo-driver/bson/primitive"
)

type Course struct {
  ID    primitive.ObjectID `bson:"_id,omitempty" json:"id"`
  Title string             `bson:"title" json:"title"`
  Desc  string             `bson:"desc" json:"desc"`
}

func main() {
  _ = godotenv.Load()
  uri := os.Getenv("MONGODB_URI")
  port := os.Getenv("PORT")
  if port == "" { port = "8080" }

  ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
  defer cancel()
  client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
  if err != nil { log.Fatal(err) }
  db := client.Database("lms")
  courses := db.Collection("courses")

  r := gin.Default()
  r.Use(func(c *gin.Context) {
    c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
    c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
    c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
    if c.Request.Method == http.MethodOptions { c.AbortWithStatus(204); return }
    c.Next()
  })

  r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })

  r.GET("/api/courses", func(c *gin.Context) {
    cur, err := courses.Find(c, map[string]any{})
    if err != nil { c.JSON(500, gin.H{"error": err.Error()}); return }
    var out []Course
    if err := cur.All(c, &out); err != nil { c.JSON(500, gin.H{"error": err.Error()}); return }
    c.JSON(200, out)
  })

  r.POST("/api/courses", func(c *gin.Context) {
    var in Course
    if err := c.BindJSON(&in); err != nil { c.JSON(400, gin.H{"error": "bad json"}); return }
    if in.Title == "" { c.JSON(400, gin.H{"error": "title required"}); return }
    res, err := courses.InsertOne(c, in)
    if err != nil { c.JSON(500, gin.H{"error": err.Error()}); return }
    in.ID = res.InsertedID.(primitive.ObjectID)
    c.JSON(201, in)
  })

  log.Println("listening on :" + port)
  if err := r.Run(":" + port); err != nil { log.Fatal(err) }
}

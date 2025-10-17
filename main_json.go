package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/gob" // 👈 Change: Use GOB for fast binary serialization
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

// --- GLOBAL VARIABLES & STRUCTS ---
type User struct {
	Id   string
	Name string
	Age  int
}

var DB *sql.DB
var RDB *redis.Client

func initDB() {

	connStr := "user=postgres password=postgres host=192.168.1.102 port=5432 dbname=cache_demo sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)

	log.Printf("Successfully connected to the PostgreSQL database!")
}

func initRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     "localhost:6377",
		Password: "",
		DB:       1,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := RDB.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}
	fmt.Println("Connected to Redis successfully!")
}

func GetUsersFromDb(ctx context.Context) ([]User, error) {
	query := `SELECT id, name, age FROM users`

	rows, err := DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var user User
		err = rows.Scan(&user.Id, &user.Name, &user.Age)
		if err != nil {
			return nil, fmt.Errorf("error scanning user row: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}

	return users, nil
}

func GetUsers(ctx context.Context) ([]User, error) {
	cacheKey := "users"
	var userList []User

	cachedData, err := RDB.Get(ctx, cacheKey).Bytes()

	if err == nil {

		if err := gobDecode(cachedData, &userList); err != nil {
			log.Printf("Error GOB decoding cached data: %s. Proceeding to DB.\n", err)
		} else {
			return userList, nil
		}
	} else if err != redis.Nil {
		return nil, fmt.Errorf("cannot get user from redis: %w", err)
	}

	userList, err = GetUsersFromDb(ctx)
	if err != nil {
		return nil, err
	}

	gobBytes, err := gobEncode(userList)
	if err != nil {
		return nil, fmt.Errorf("failed to GOB marshal user data: %w", err)
	}

	expiration := 15 * time.Second
	err = RDB.Set(ctx, cacheKey, gobBytes, expiration).Err()
	if err != nil {
		// Log the warning, but return the data anyway
		log.Printf("Warning: Failed to set user cache: %s\n", err)
	}

	return userList, nil
}

func gobEncode(data interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gobDecode(data []byte, target interface{}) error {
	buf := bytes.NewBuffer(data)
	dec := gob.NewDecoder(buf)
	return dec.Decode(target)
}

func GetUserById(ctx context.Context, userId string) (*User, error) {
	query := `SELECT id, name, age FROM users where id=$1`

	var user User

	err := DB.QueryRowContext(ctx, query, userId).Scan(&user.Id, &user.Name, &user.Age)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func GetUserByIdHandler(c *gin.Context) {
	ctx := c.Request.Context()

	userId := c.Query("userid")

	log.Printf("user id %s", userId)

	user, err := GetUserById(ctx, userId)
	if err != nil {
		log.Printf("[ERROR]: Cannot get user by id %s", err)
		c.AbortWithStatusJSON(500, gin.H{
			"error": "internal server erro",
		})
		return
	}

	c.JSON(200, &user)
}
func GetUserHandler(c *gin.Context) {
	ctx := c.Request.Context()

	users, err := GetUsers(ctx)

	if err != nil {
		log.Printf("[ERROR]: Failed to get users %s", err)
		c.AbortWithStatusJSON(500, gin.H{
			"error": "Cannot get users",
		})
		return
	}

	c.JSON(200, users)
}

func main() {

	r := gin.Default()

	initRedis()
	initDB()

	r.GET("/api/users", GetUserHandler)
	r.GET("/api/user", GetUserByIdHandler)

	r.Run(":8080")
}

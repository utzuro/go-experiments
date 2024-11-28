package main

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type User struct {
	Name string
	Age  int
}

func main() {
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		Protocol: 2,
	})

	ctx := context.Background()

	// ----------------- String -----------------

	err := client.Set(ctx, "user", "void", 0).Err()
	if err != nil {
		panic(err)
	}

	val, err := client.Get(ctx, "user").Result()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Current user: %s\n", val)

	// ----------------- Hash -----------------
	user := []string{
		"name", "void",
		"age", "20",
	}

	resp, err := client.HSet(ctx, "user:1", user).Result()

	if err != nil {
		panic(err)
	}

	fmt.Println("Resp: ", resp)

	age, err := client.HGet(ctx, "user", "Age").Result()
	if err != nil {
		panic(err)
	}

	fmt.Println("Age: ", age)

	u, err := client.HGetAll(ctx, "user").Result()
	if err != nil {
		panic(err)
	}

	fmt.Println("Hashed user: ", u)

}

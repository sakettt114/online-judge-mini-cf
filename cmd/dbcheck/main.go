package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

func main() {

	fmt.Println("Starting DB check")

	ctx, cancel := context.WithTimeout(context.Background(), 5000*time.Millisecond)
	defer cancel()

	pool, err := pgxpool.New(ctx, "")
	if err != nil {
		fmt.Println("Could not set up Db pool :", err)
		return
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fmt.Println("Could not connect to PostgreSQL:", err)
		return
	}
	fmt.Println("Connected to PostgreSQL")

	var title,difficulty string;
	problemID := 1

	err = pool.QueryRow(ctx, "SELECT title,difficulty FROM problems WHERE id = $1" , problemID,).Scan(&title,&difficulty)

	if err!= nil{
		fmt.Println("Could not read Problem :",err)
		return
	}
	
	fmt.Println(title,difficulty)
}

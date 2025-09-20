package main

import (
	"fmt"

	"ntvviktor.com/redis-from-scratch/server"
)

func main() {
	fmt.Println("Starting server...")
	server.RunIOMultiplexingServer()
}
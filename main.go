package main

import (
	"fmt"
	"study/feature1"
	simpleconnection "study/feature_postgres/simple_connection"
)

func main() {
	fmt.Println("git")
	feature1.Feature1()
	simpleconnection.CheckConnect()
}

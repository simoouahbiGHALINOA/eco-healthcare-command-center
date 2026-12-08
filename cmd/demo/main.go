package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-healthcare-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "encounter", Priority: 5},
		{ID: "secondary", Action: "encounter", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Clinical care operations: %v\n", result.Accepted)
}

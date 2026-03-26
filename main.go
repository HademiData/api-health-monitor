package main

import (
	healthService "api-health-monitor/services"
	"fmt"
)

func main() {
	services := []string{
		"https://google.com",
		"https://github.com",
		"http://localhost:8080/",
		"https://www.bing.com",
		"https://ghgprotocol.org/",
	}

	for _, service := range services {
		go healthService.CheckAPI(service)
	}
	fmt.Scanln()
}

package healthService

import (
	"fmt"
	"net/http"
	"time"
)

func CheckAPI(url string) {
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err := client.Get(url)

	if err != nil {
		fmt.Println(url, "DOWN", err)
		return
	}
	fmt.Println(url, resp.Status)
}

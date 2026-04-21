package main

import (
	"fmt"
	"net/http"
	"sort"
	"time"
)

type Result struct {
	URL string
	Duration time.Duration
	Status int
	Error error
}

func fetch (url string, ch chan Result) {
	start := time.Now()
	resp, err := http.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		ch <- Result{URL: url, Duration: elapsed, Error: err}
		return 
	}

	defer resp.Body.Close()

	ch <- Result{URL: url, Duration: elapsed, Status: resp.StatusCode}

}



func main() {
	ch := make(chan Result)
	urls := []string{
		"https://example.com",
        "https://google.com",
		"https://github.com",
	}

	for _, url := range urls {
		go fetch(url, ch)
	}

	results := make ([]Result, 0, len(urls))

	
	for range urls {
		r := <- ch
		results = append(results, r) 
	}
	sort.Slice(results, func  (i,j int) bool {
		return results[i].Duration < results[j].Duration

	})
	fmt.Println(results)


}
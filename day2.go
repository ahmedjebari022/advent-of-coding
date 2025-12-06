package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func day2() {
	sum := 0
	data := fetchDataDay2("https://adventofcode.com/2025/day/2/input")
	// data := "11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124"
	ranges := splitData(data)
	for _, rs := range ranges {
		fmt.Printf("range: %s\n", rs)
		r := strings.Split(rs, "-")
		begin, _ := strconv.Atoi(r[0])
		end, _ := strconv.Atoi(r[1])
		for i := begin; i <= end; i++ {
			is := strconv.Itoa(i)
			if len(is)%2 != 0 {
				continue
			}
			if is[:(len(is)/2)] == is[(len(is)/2):] || is[0] == '0' {
				sum += i
			}
		}
	}
	fmt.Println(sum)
}

func fetchDataDay2(url string) string {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("error while getting the data %s", err.Error())
		return ""
	}
	sessionVal := "53616c7465645f5f5b92224eeb8145edf4bf5d233312578cb2f4ff54ba008dd7ee6be6ceeca3f0648dbefaa99ce34af1185ab1534b18de2c2ae99fd410a6f161"

	cookie := &http.Cookie{
		Name:  "session",
		Value: sessionVal,
	}

	req.AddCookie(cookie)
	client := &http.Client{}

	res, err := client.Do(req)
	if err != nil {
		log.Fatalf("error while getting the data %s", err.Error())
		return ""
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err.Error())
	}
	return string(data)
}

func splitData(ranges string) []string {
	d := strings.Split(ranges, ",")
	return d
}

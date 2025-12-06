package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
)

type dial struct {
	point    int
	password int
}

func main() {
	// lines := []string{
	// 	"L68", "L30", "R48", "L5", "R60", "L55", "L1", "L99", "R14", "L82",
	// }
	day2()
}

func fetchData(url string) []string {
	lines := []string{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("error while getting the data %s", err.Error())
		return []string{}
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
		return []string{}
	}
	defer res.Body.Close()
	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func (d *dial) rotateRight(distance int) {
	fmt.Printf("R-%d:%d\n", d.point, distance)
	for distance > 0 {
		if d.point+distance > 99 {
			add := 99 - d.point + 1
			distance -= add
			d.point = 0
			d.password += 1
			fmt.Println("points to 0")
		} else {
			d.point += distance
			distance = 0
		}
	}
}

func (d *dial) rotateLeft(distance int) {
	fmt.Printf("L-%d:%d\n", d.point, distance)
	for distance > 0 {
		if d.point-distance < 0 {
			if d.point != 0 {
				fmt.Println("points to 0")
				d.password += 1
			}
			sub := d.point + 1
			distance -= sub
			d.point = 99
		} else {
			d.point -= distance
			distance = 0
		}
	}
	if d.point == 0 {
		d.password += 1
		fmt.Println("points to 0")
	}
}

package main

import "fmt"

const (
	minTemp = 15
	maxTemp = 30
)

func main() {
	var departments int

	_, err := fmt.Scan(&departments)
	if err != nil {
		return
	}

	for range departments {
		var employees int

		_, err = fmt.Scan(&employees)
		if err != nil {
			return
		}

		low := minTemp
		high := maxTemp

		for range employees {
			var (
				sign string
				temp int
			)

			_, err = fmt.Scan(&sign, &temp)
			if err != nil {
				return
			}

			if sign == ">=" && temp > low {
				low = temp
			}

			if sign == "<=" && temp < high {
				high = temp
			}

			if low > high {
				fmt.Println(-1)
			} else {
				fmt.Println(low)
			}
		}
	}
}

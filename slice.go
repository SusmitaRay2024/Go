package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4}

	numbers = append(numbers, 5)

	fmt.Println(numbers)
}

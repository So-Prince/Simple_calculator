package main

import "fmt"

func addition() {
	var n int
	var number float64
	var sum float64

	fmt.Print("How many numbers do you want to add? ")

	_, err := fmt.Scan(&n)
	if err != nil {
		fmt.Println("Input error")
		return
	}

	if n == 0 {
		fmt.Println("Maths error")
		return
	}

	for i := 1; i <= n; i++ {
		fmt.Printf("Enter number %d: ", i)

		_, err := fmt.Scan(&number)
		if err != nil {
			fmt.Println("Input error")
			return
		}

		sum += number
	}

	fmt.Println("The total sum is:", sum)
}

func main() {
	addition()
}

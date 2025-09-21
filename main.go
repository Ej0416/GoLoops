package main

import (
	"fmt"
)

// func printPrimes(max int) {
// 	for n := range max + 1 {
// 		num := n
// 		if num == 2 {
// 			fmt.Println("prime", num)
// 			continue
// 		}

// 		if num%2 == 0 {
// 			continue
// 		}

// 		isPrime := true

// 		limit := int(math.Sqrt(float64(num)))
// 		for i := 3; i <= limit; i ++ {
// 			if num%i == 0 {
// 				isPrime = true
// 				break
// 			}
// 		}
// 		if isPrime {
// 			fmt.Println("prime", num)
// 		}
// 	}
// }

func countConnections(groupSize int) int {
	var numberOFConnections [][2]int;
	// y = n(n-1)/2; where n = size; y = connection
	for i := 1; i <= groupSize; i++{
		for j := i; j < groupSize; j++{
			numberOFConnections = append(numberOFConnections, [2]int{i,j})
		}
	}
	return len(numberOFConnections)
}

func fizzBuzz()  {
	for i:= 1; i <= 100; i++{
		switch{
			case i % 15 == 0:
				fmt.Println("FizzBuzz") 
			case i % 3 == 0:
				fmt.Println("Fizz")
			case i % 5 == 0:
				fmt.Println("Buzz");
			default:
				fmt.Println(i)			
		}
	}
}

// func test(max int) {
// 	fmt.Printf("Primes up to %v:\n", max)
// 	printPrimes(max)
// 	fmt.Println("===============================================================")
// }

func main() {
	fmt.Println("app start: connection count: ",countConnections(4))
	fizzBuzz()
}

package main

import (
	"fmt"
)

func IsPalindromo(word string) bool {
	r := []rune(word)

	fmt.Println("word:", word, "rune", r)

	for i := 0; i < len(r)/2; i++ {
		if r[i] != r[len(r)-1-i] {
			return false
		}
	}

	return true
}

func SumSlices(nums ...[]int) ([]int, int) {
	fmt.Println(nums)

	var sums []int

	for _, item := range nums {
		sums = append(sums, Sum(item))
	}

	return sums, Sum(sums)
}

func Sum(numbers []int) int {
	sum := 0

	for _, i := range numbers {
		sum += i
	}

	return sum
}

func main() {
	s := "Olá" // Unicode -> UTF-8  [79, 108, 225]
	fmt.Println(s)
	fmt.Println(len(s))
	fmt.Println([]rune(s))
	fmt.Println(len([]rune(s)))
}

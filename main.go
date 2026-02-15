package main

import "fmt"

func main() {
	numbersList := []int{1, 2, 3, 4}

	doubledList := transformList(&numbersList, double)
	tripledList := transformList(&numbersList, triple)

	fmt.Println("Doubled List", doubledList)
	fmt.Println("Tripled List", tripledList)

}

func transformList(list *[]int, transform func(int) int) []int {
	dNum := []int{}

	for _, nL := range *list {
		dNum = append(dNum, transform(nL))
	}

	return dNum
}

func double(num int) int {
	return num * 2
}

func triple(num int) int {
	return num * 3
}

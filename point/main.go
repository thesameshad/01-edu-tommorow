package main

// import (
// 	"github.com/01-edu/z01"
// )

// type point struct {
// 	x int
// 	y int
// }

// func setPoint(ptr *point) {
// 	ptr.x = 42
// 	ptr.y = 21
// }

// func main() {
// 	points := &point{}

// 	setPoint(points)
// 	printStr("x = ")
// 	checkAndPrint(points.x)
// 	printStr(", y = ")
// 	checkAndPrint(points.y)
// 	z01.PrintRune('\n')
// }

// func printStr(s string) {
// 	for _, v := range s {
// 		z01.PrintRune(v)
// 	}
// }

// func checkAndPrint(r int) {
// 	c := '0'
// 	if r == 0 {
// 		z01.PrintRune(c)
// 		return
// 	}
// 	for i := 1; i <= r%10; i++ {
// 		c++
// 	}
// 	for i := -1; i >= r%10; i-- {
// 		c++
// 	}
// 	if r/10 != 0 {
// 		checkAndPrint(r / 10)
// 	}
// 	z01.PrintRune(c)
// }

import "github.com/01-edu/z01"

type ers struct {
	x, y int
}

func setPoint(ptr *ers) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &ers{}

	setPoint(points)
	str1 := "x = "
	str2 := ", y = "
	printText(str1)
	printNum(points.x)
	printText(str2)
	printNum(points.y)
	z01.PrintRune('\n')
}

func printNum(num int) {
	c := '0'
	if num/10 == 0 {
		return
	}
	for i := 0; i < num/10; i++ {
		c++
	}
	z01.PrintRune(c)

	if num/10 != 0 {
		printNum(num % 10 * 10)
	}
}

func printText(s string) {
	for _, v := range s {
		z01.PrintRune(v)
	}
}

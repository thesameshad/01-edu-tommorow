package main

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
	var NumRune []rune
	for num > 0 {
		digit := rune(num%10 + '0')
		NumRune = append(NumRune, digit)
		num /= 10
	}
	for i := len(NumRune) - 1; i >= 0; i-- {
		z01.PrintRune(NumRune[i])
	}
}

func printText(s string) {
	for i := 0; i < len(s); i++ {
		z01.PrintRune(rune(s[i]))
	}
}

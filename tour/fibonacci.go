package main

import "fmt"

// fibonacci is a function that returns
// a function that returns an int.
var num  = []int{0,1}
func fibonacci() func() int {
	 return func () int{
		num = append(num,(num[len(num)-1]+num[len(num)-2]))
		return int(num[len(num)-1])
	}
}

func main() {
	f := fibonacci()
	for i := 0; i < 10; i++ {
		fmt.Println(f())
	}
}


package main

import (
	"fmt"
	"golang.org/x/tour/wc"
)

func WordCount(s string) map[string]int {
	key := ""
	s += " "
	m := make(map[string]int)
	for i,v := range s {
		fmt.Println(i,string(v))
		if string(v) != " "{
			key+=string(v)	
		}else{
			fmt.Println(key)
			_,t := m[string(key)]
			if t{
				m[string(key)]+=1
			}else{
				m[string(key)]=1
			}
			key = ""
		}
	}
	fmt.Println(m)
	return m
}

func main() {
	wc.Test(WordCount)
}

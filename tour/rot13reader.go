package main

import (
	"io"
	"os"
	"strings"
)

type rot13Reader struct {
	r io.Reader
}

func (rd rot13Reader) Reader() io.Reader{
	arr:=make([]byte,64)
	rd.r.Read(arr)
	for idx,v:= range arr{
		v+=13
		if v>122{
			v=97+(v-123)
		}
		arr[idx]=v
	}
	return strings.NewReader(string(arr)) 
}

func main() {
	s := strings.NewReader("Lbh penpxrq gur pbqr!")
	r := rot13Reader{s}.Reader()
	io.Copy(os.Stdout, r)
}


package main

import (
	"io"
	"os"
)

func main() {
	stdin := os.Stdin.Name()
	f, err := os.Open(stdin)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	io.Copy(os.Stdout, f)
}

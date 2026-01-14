package main

import (
	"fmt"
	"log"
)

func main() {
	chunks,err := SplitAudio("normalized.wav","chunks")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Gnerated chunks:")
	for _,c := range chunks {
		fmt.Println(c)
	}
}
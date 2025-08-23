package main

import (
	"fmt"
	"os"

	ipp "github.com/Ulbora/imageCopier/copier"
)

func main() {

	csvFile := os.Args[1:]

	fmt.Print("args: ")
	// fmt.Println(args)
	fmt.Println(csvFile[0])
	var imp ipp.Processor
	impi := imp.New()
	impi.ProcessImages(csvFile[0])
}

//go mod init github.com/Ulbora/imageCopier

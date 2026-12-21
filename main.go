package main

import "fmt"

func main() {
	var output []token
	var err error

	output, err = tokenize("2total = 10 + 3.14;")
	if err != nil {
		fmt.Println("REJECT:" + err.Error())
	} else {
		fmt.Print("ACC case: ")
		fmt.Println(show(output))
	}

	output, err = tokenize("total = ( ( harga + 500 ) * jumlah);")
	if err != nil {
		fmt.Println("REJECT:" + err.Error())
	} else {
		fmt.Print("ACC case: ")
		fmt.Println(show(output))
	}
}
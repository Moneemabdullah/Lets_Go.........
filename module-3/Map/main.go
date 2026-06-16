package main

import "fmt"

func main() {

	// var mymap map[string]int
	mymap := make(map[string]int)

	mymap["phone1"] = 7345678901
	mymap["phone2"] = 7345678902

	fmt.Println(mymap)

}

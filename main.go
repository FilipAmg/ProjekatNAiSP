package main

import (
	"fmt"
	"os"
)

func main() {
	hll, err := NewHLL(10) // m = 1024 registara
	if err != nil {
		panic(err)
	}

	for i := 0; i < 10000; i++ {
		hll.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	// duplikati ne smeju da menjaju procenu
	for i := 0; i < 10000; i++ {
		hll.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	fmt.Println("procena:", hll.Estimate()) // oko 10000

	os.WriteFile("hll.bin", hll.Serialize(), 0644)
	data, _ := os.ReadFile("hll.bin")
	hll2, err := DeserializeHLL(data)
	if err != nil {
		panic(err)
	}
	fmt.Println("posle ucitavanja:", hll2.Estimate()) // ista vrednost
}

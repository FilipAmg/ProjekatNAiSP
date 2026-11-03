package main

import (
	"fmt"
	"os"
)

func main() {
	bf := NewBloomFilter(1000, 0.01)
	bf.Add([]byte("jabuka"))
	bf.Add([]byte("kruska"))

	err := os.WriteFile("bloom.bin", bf.Serialize(), 0644)
	if err != nil {
		panic(err)
	}

	data, err := os.ReadFile("bloom.bin")
	if err != nil {
		panic(err)
	}

	bf2, err := DeserializeBloomFilter(data)
	if err != nil {
		panic(err)
	}

	fmt.Println("m:", bf2.m, "k:", bf2.k)
	fmt.Println(bf2.Contains([]byte("jabuka"))) // true
	fmt.Println(bf2.Contains([]byte("kruska"))) // true
	fmt.Println(bf2.Contains([]byte("sljiva"))) // false (skoro sigurno)
}

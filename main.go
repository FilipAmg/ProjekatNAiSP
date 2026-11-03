package main

import "fmt"

func main() {
	bf := NewBloomFilter(1000, 0.01)
	fmt.Println("m:", bf.m, "k:", bf.k)

	bf.Add([]byte("jabuka"))
	fmt.Println(bf.Contains([]byte("jabuka"))) // true
	fmt.Println(bf.Contains([]byte("kruska"))) // false (skoro sigurno)
}

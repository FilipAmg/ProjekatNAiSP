package main

import "fmt"

func main() {
	cms := NewCountMinSketch(0.01, 0.01)
	fmt.Println("m:", cms.m, "k:", cms.k)

	for i := 0; i < 5; i++ {
		cms.Add([]byte("jabuka"))
	}
	for i := 0; i < 2; i++ {
		cms.Add([]byte("kruska"))
	}

	fmt.Println(cms.Estimate([]byte("jabuka"))) // 5
	fmt.Println(cms.Estimate([]byte("kruska"))) // 2
	fmt.Println(cms.Estimate([]byte("sljiva"))) // 0 (skoro sigurno)
}

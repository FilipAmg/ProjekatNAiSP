package main

import (
	"fmt"
	"os"
)

func main() {
	cms := NewCountMinSketch(0.01, 0.01)
	for i := 0; i < 5; i++ {
		cms.Add([]byte("jabuka"))
	}
	for i := 0; i < 2; i++ {
		cms.Add([]byte("kruska"))
	}

	err := os.WriteFile("cms.bin", cms.Serialize(), 0644)
	if err != nil {
		panic(err)
	}

	data, err := os.ReadFile("cms.bin")
	if err != nil {
		panic(err)
	}

	cms2, err := DeserializeCountMinSketch(data)
	if err != nil {
		panic(err)
	}

	fmt.Println("m:", cms2.m, "k:", cms2.k)
	fmt.Println(cms2.Estimate([]byte("jabuka"))) // 5
	fmt.Println(cms2.Estimate([]byte("kruska"))) // 2
	fmt.Println(cms2.Estimate([]byte("sljiva"))) // 0 (skoro sigurno)
}

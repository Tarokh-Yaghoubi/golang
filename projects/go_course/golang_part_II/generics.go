
package main

import "fmt"

// we can use generics this way in golang: 

type gasEngine struct {
	gallons float32
	mpg 	float32
}

type electricEngine struct {
	kwh		float32
	mpkwh	float32
}

type car [T gasEngine | electricEngine] struct {
	carMake string
	carModel string
	engine T
}


func main() {
	var intSlice = []int{1, 2, 3}
	fmt.Println(sumSlice[int](intSlice))

	var float32Slice = []float32{1, 2, 3, 4, 5}
	fmt.Println(sumSlice[float32](float32Slice))


	// defining two different cars with different engines,
	// each car has carMake and carModel, but it may have gasEngine or electricEngine
	// so it may 
	var gasCar = car[gasEngine] {
		carMake: "Honda",
		carModel: "Civic",
		engine: gasEngine {
			gallons: 12.4,
			mpg: 40,
		},
	}

	var electricCar = car[electricEngine] {
		carMake: "Mercedes Benz",
		carModel: "E300",
		engine: electricEngine {
			kwh: 57.5,
			mpkwh: 4.17,
		},
	}
}

func sumSlice[T float64 | float32 | int](slice []T) T {
	var sum T 
	for _, v := range slice {
		sum += v
	}

	return sum
}

// we can also use 'any' keyword were it fits
func isEmpty[T any](slice []T) bool {
	return len(slice) == 0
}

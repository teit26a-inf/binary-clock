package binaryclock

import "fmt"

func ExampleUnary() {
	fmt.Printf("%q\n", Unary(5))
	fmt.Printf("%q\n", Unary(1))
	fmt.Printf("%q\n", Unary(0))

	// Output:
	// "*****"
	// "*"
	// ""
}

func ExampleBinary() {
	fmt.Printf("%q\n", Binary(21, 6))
	fmt.Printf("%q\n", Binary(5, 3))
	fmt.Printf("%q\n", Binary(59, 6))
	fmt.Printf("%q\n", Binary(0, 6))
	fmt.Printf("%q\n", Binary(1, 1))

	// Output:
	// ".*.*.*"
	// "*.*"
	// "***.**"
	// "......"
	// "*"
}

func ExampleClock() {
	fmt.Print(Clock(21, 34, 36))
	fmt.Println()
	fmt.Print(Clock(0, 0, 1))

	// Output:
	// .*.*.*
	// *...*.
	// *..*..
	//
	// ......
	// ......
	// .....*
}

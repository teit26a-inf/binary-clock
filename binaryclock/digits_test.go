package binaryclock

import "fmt"

func ExampleBCD() {
	fmt.Printf("%q\n", BCD(21))
	fmt.Printf("%q\n", BCD(59))
	fmt.Printf("%q\n", BCD(7))

	// Output:
	// "..*. ...*"
	// ".*.* *..*"
	// ".... .***"
}

func ExampleValue() {
	fmt.Println(Value(".*.*.*"))
	fmt.Println(Value("***.**"))
	fmt.Println(Value("*"))
	fmt.Println(Value("......"))
	fmt.Println(Value(""))

	// Output:
	// 21
	// 59
	// 1
	// 0
	// 0
}

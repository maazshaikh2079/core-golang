package main

func main() {
	// while loop
	// i := 1
	// for i <= 2000000 {
	// for i <= 20 {
	// 	println(i)
	// 	i = i + 1
	// }

	// infinte loop
	// for {
	// 	println(true)
	// }

	// classic for loop (C-style loop)
	for i := 1; i <= 10; i++ {
		println(i)
	} // 1 ... 10
	println()

	// mordern range for loop (Python-style loop)
	for i := range 11 {
		println(i)
	} // 0 ... 10
	println()

	// break
	for i := 1; i <= 10; i++ {
		if i == 6 {
			break
		}
		println(i)
	} // 1 ... 10
	println()

	// continue
	for i := 1; i <= 10; i++ {
		if i == 6 {
			continue
		}
		println(i)
	} // 1 ... 10
	println()

}

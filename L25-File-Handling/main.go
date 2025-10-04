// package main

// import (
// 	"fmt"
// 	"os"
// )

// func main() {
// 	file, err := os.Open("sample.txt")
// 	if err != nil {
// 		// log the error
// 		panic(err)
// 	}

//  defer file.Close()

// 	fileInfo, err := file.Stat()
// 	if err != nil {
// 		// log the error
// 		panic(err)
// 	}

// 	fmt.Println("file name:", fileInfo.Name())           // file name: sample.txt
// 	fmt.Println("is Directory:", fileInfo.IsDir())       // is Directory: false
// 	fmt.Println("file size:", fileInfo.Size())           // file size: 20
// 	fmt.Println("file permission:", fileInfo.Mode())     // file permission: -rw-rw-rw-
// 	fmt.Println("file modified at:", fileInfo.ModTime()) // file modified at: 2025-10-03 21:11:52.4883177 +0530 IST

// }

// // Output:-
// // file name: sample.txt
// // is Directory: false
// // file size: 20
// // file permission: -rw-rw-rw-
// // file modified at: 2025-10-03 21:11:52.4883177 +0530 IST

/////////////////////////////////////////////////////////////////////

// // read file

// package main

// import (
// 	"fmt"
// 	"os"
// )

// func main() {

// 	// read file
// 	file, err := os.Open("sample.txt")
// 	if err != nil {
// 		panic(err)
// 	}

// 	defer file.Close()

// 	fileInfo, err := file.Stat()
// 	if err != nil {
// 		panic(err)
// 	}

// 	// buf := make([]byte, 18)
// 	buffer := make([]byte, fileInfo.Size())

// 	length, err := file.Read(buffer)
// 	if err != nil {
// 		panic(err)
// 	}

// 	fmt.Println("File name:", fileInfo.Name())   // File name: sample.txt
// 	fmt.Println("File size:", fileInfo.Size())   // File size: 20
// 	fmt.Println("File length:", length)          // File length: 20
// 	fmt.Println("File content:", string(buffer)) // File data: Sample File 1 Text
// 	//
// 	fmt.Println("File data:-")
// 	for i := range buffer {
// 		fmt.Printf("index: %d, value: %s\n", i, string(buffer[i]))
// 	}
// 	// 	File data:-
// 	// index: 0, value: S
// 	// index: 1, value: a
// 	// index: 2, value: m
// 	// index: 3, value: p
// 	// index: 4, value: l
// 	// index: 5, value: e
// 	// index: 6, value:
// 	// index: 7, value: F
// 	// index: 8, value: i
// 	// index: 9, value: l
// 	// index: 10, value: e
// 	// index: 11, value:
// 	// index: 12, value: 1
// 	// index: 13, value:
// 	// index: 14, value: T
// 	// index: 15, value: e
// 	// index: 16, value: x
// 	// index: 17, value: t
// 	// index: 18, value:
// 	// index: 19, value:

// }

// // Output:-
// // File name: sample.txt
// // File size: 20
// // File length: 20
// // File content: Sample File 1 Text
// //
// // File data:-
// // index: 0, value: S
// // index: 1, value: a
// // index: 2, value: m
// // index: 3, value: p
// // index: 4, value: l
// // index: 5, value: e
// // index: 6, value:
// // index: 7, value: F
// // index: 8, value: i
// // index: 9, value: l
// // index: 10, value: e
// // index: 11, value:
// // index: 12, value: 1
// // index: 13, value:
// // index: 14, value: T
// // index: 15, value: e
// // index: 16, value: x
// // index: 17, value: t
// // index: 18, value:
// // index: 19, value:

/////////////////////////////////////////////////////////////////////

// package main

// import (
// 	"fmt"
// 	"os"
// )

// func main() {
// 	data, err := os.ReadFile("sample2.txt")
// 	if err != nil {
// 		panic(err)
// 	}

// 	fmt.Println(string(data))
// 	// Sample File 2 Text
// 	//
// }

// // Output:-
// // Sample File 2 Text
// //

/////////////////////////////////////////////////////////////////////

// read folders

// package main

// import (
// 	"fmt"
// 	"os"
// )

// func main() {

// 	// read folders
// 	// dir, err := os.Open(".") // dir = L25-File-Handling
// 	dir, err := os.Open("../") // dir = crash_course
// 	if err != nil {
// 		panic(err)
// 	}

// 	defer dir.Close()

// 	// dirInfo, err := dir.ReadDir(2) // only 2 DirEntry records
// 	dirInfo, err := dir.ReadDir(0) // all DirEntry records
// 	if err != nil {
// 		panic(err)
// 	}
// 	// 	If n > 0, ReadDir returns at most n DirEntry records. In this case, if ReadDir returns an empty slice, it will return an error explaining why. At the end of a directory, the error is io.EOF.
// 	// If n <= 0, ReadDir returns all the DirEntry records remaining in the directory. When it succeeds, it returns a nil error (not io.EOF).

// 	for _, f := range dirInfo {
// 		if f.IsDir() {
// 			fmt.Println("Folder name:", f.Name())
// 		} else {
// 			fmt.Println("File name:", f.Name())
// 		}
// 	}
// 	// Folder name: .vscode
// 	// Folder name: L1-Hello-World
// 	// ...
// 	// Folder name: L25-File-Handling
// 	// File name: link.md
// }

// // Output:-
// // Folder name: .vscode
// // Folder name: L1-Hello-World
// // ...
// // Folder name: L25-File-Handling
// // File name: link.md

/////////////////////////////////////////////////////////////////////

// create a file

// package main

// import "os"

// func main() {

// 	// create a file
// 	file, err := os.Create("sample3.txt")
// 	if err != nil {
// 		panic(err)
// 	}

// 	defer file.Close()

// 	// file.WriteString("Sample File 3")
// 	// file.WriteString(" text")
// 	// OR
// 	bytes := []byte("Sample File 3 text")
// 	file.Write(bytes)

// }

// // Output:-
// // sample3.txt:-
// // Sample File 3 text

/////////////////////////////////////////////////////////////////////

// read and write to another file (streaming fashion)

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

// func main() {

// 	// read and write to another file (streaming fashion)

// 	srcFile, err := os.Open("sample4.txt")
// 	if err != nil {
// 		panic(err)
// 	}

// 	defer srcFile.Close()

// 	destFile, err := os.Create("sample5.txt")
// 	if err != nil {
// 		panic(err)
// 	}

// 	defer destFile.Close()

// 	reader := bufio.NewReader(srcFile)
// 	writer := bufio.NewWriter(destFile)

// 	for {
// 		byte, err := reader.ReadByte()
// 		if err != nil {
// 			if err.Error() != "EOF" {
// 				panic(err)
// 			}
// 			break
// 		}

// 		error := writer.WriteByte(byte)
// 		if error != nil {
// 			panic(error)
// 		}
// 	}

// 	writer.Flush()

// 	fmt.Println("Written to new file sucessfully")
// }

// // Output:-
// // Written to new file sucessfully
// // srcFile (sample4.txt):-
// // Sample File 4 text

// // destFile (sample5.txt):-
// // Sample File 4 text

/////////////////////////////////////////////////////////////////////

// file copy in Go

// package main

// import (
// 	"fmt"
// 	"io"
// 	"os"
// )

// func main() {

// 	// file copy in Go
// 	src, _ := os.Open("sample4.txt")
// 	defer src.Close()

// 	dst, _ := os.Create("sample5.txt")
// 	defer dst.Close()

// 	io.Copy(dst, src)

// 	fmt.Println("Content copied to new file sucessfully")

// }

// // Output:-
// // Content copied to new file sucessfully
// // srcFile (sample4.txt):-
// // Sample File 4 text

// // destFile (sample5.txt):-
// // Sample File 4 text

/////////////////////////////////////////////////////////////////////

// delete a file

package main

import (
	"fmt"
	"os"
)

func main() {

	// delete a file
	err := os.Remove("sample6.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("file deleted sucessfully")
}

// Output:-
// file deleted sucessfully

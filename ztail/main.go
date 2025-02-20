package main

import (
	"fmt"
	"os"
)

func stringToInt(str string) int {
	result := 0
	for i := 0; i < len(str); i++ {
		// Convert each character to its integer representation
		result = result*10 + int(str[i]-'0')
	}
	return result
}

func main() {
	errCount := 0
	args := os.Args
	files := args[3:]
	length := stringToInt(args[2]) // Convert the argument to an integer manually

	for _, v := range files {
		file, err := os.Open(v)
		if err != nil {
			fmt.Println(err.Error())
			errCount++
			continue
		}

		// Get the file size
		fileInfo, err := file.Stat()
		if err != nil {
			fmt.Println(err.Error())
			errCount++
			file.Close()
			continue
		}

		// Calculate the position to seek
		fileSize := fileInfo.Size()
		var startPos int64
		if fileSize > int64(length) {
			startPos = fileSize - int64(length)
		} else {
			startPos = 0
		}

		// Seek to the correct position
		file.Seek(startPos, 0)

		// Prepare a buffer to read the last 'length' bytes
		buff := make([]byte, length)
		_, err = file.Read(buff)
		file.Close()
		if err != nil {
			fmt.Println(err.Error())
			errCount++
		} else {
			// Output the result
			fmt.Printf("==> %v <==\n", v)
			fmt.Printf("%s", string(buff))
		}
	}
	if errCount > 0 {
		// Ensure this print is not indented
		fmt.Println("exit status 1")
		os.Exit(1)
	}
	// Exit with status 0 if no errors occurred
	fmt.Println("exit status 0")
	os.Exit(0)
}

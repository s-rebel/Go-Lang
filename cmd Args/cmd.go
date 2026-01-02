package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Printf("%v\n", os.Args)
	fmt.Println("Path:", os.Args[0])
	fmt.Println("Args1:", os.Args[1])
	fmt.Println("Args2:", os.Args[2])
}

// PS D:\Desktop\GO\cmd Args> go run .\cmd.go hey Hi
// [C:\Users\saglawe\AppData\Local\Temp\1\go-build3417316209\b001\exe\cmd.exe hey Hi]
// Path: C:\Users\saglawe\AppData\Local\Temp\1\go-build3417316209\b001\exe\cmd.exe
// Args1: hey
// Args2: Hi

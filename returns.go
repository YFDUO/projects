package main

import (
    "fmt"
)

func Okak() (string, string, int, float32) {
    return "Foo", "Bochka", 67, 67.69
}

func main() {
    n1, n2, n3, n4 := Okak()
    fmt.Println(n1, n2, n3, n4)

    _, n6, n7, n8 := Okak()
    fmt.Println(n6, n7, n8)
}

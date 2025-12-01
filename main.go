package main

import (
	"fmt"
	"time"
)

// Loop 1 - 5
// Mencetak angka
// Sleep(300ms) supaya output terlihat bergantian dengan goroutine lain (real concurrency)
func printAngka() {
    for i := 1; i <= 5; i++ {
        fmt.Println("Angka:", i)
        time.Sleep(300 * time.Millisecond)
    }
}

// Mirip printAngka() tapi mencetak huruf.
func printHuruf() {
    for _, h := range []string{"A", "B", "C", "D", "E"} {
        fmt.Println("Huruf:", h)
        time.Sleep(300 * time.Millisecond)
    }
}

// Dengan menambahkan keyword go di depan fungsi,
// Go akan menjalankan fungsi tersebut secara paralel/background,
// bukan secara sequential.
// Karena itu output huruf dan angka tercampur.
func main() {
    go printAngka() // dijalankan sebagai goroutine
    go printHuruf() // dijalankan sebagai goroutine

    time.Sleep(2 * time.Second) // tunggu semua goroutine selesai
}

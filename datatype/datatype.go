package main

import (
	"fmt"
	"strings"
)

func main() {
	var title string = "Belajar Golang"
	var year int = 2026
	platform := "WPU Course"
	var i8 int8 = 127
	var f32 float32 = 33.4
	var isLoggedIn = true
	message := "Welcome to Golang project"
	note := `You're goint to become 
	a Golang expert`
	name := "Robin"


	const pi = 3.14

	fmt.Println("Judul:", title)
	fmt.Println("Tahun:", year)
	fmt.Println("Platform:", platform)
	fmt.Println("Nilai Pi =", pi)
	fmt.Printf("Nilai i8 = %v\n", i8)
	fmt.Printf("Nilai f32 = %v\n", f32)
	fmt.Println("Status login?", isLoggedIn)
	fmt.Println("Message:", message)
	fmt.Println("Note:", note)
	fmt.Println(message + ", " + name + "!")
	fmt.Println(len(message))
	fmt.Println("Msg uppercase:", strings.ToUpper(message) + "!")
	fmt.Println("Note lowercase:", strings.ToLower(note))
	fmt.Println("Is message contains Golang?", strings.Contains(message, "Golang"))
	splits := strings.Split(note, " ")
	fmt.Println("Split: ", splits)
	newMsg := strings.ReplaceAll(message, "Golang", "my")
	fmt.Println("New message:", newMsg)
	var conv int = int(f32)
	fmt.Println("Konversi f32 =", conv)
}
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("🤖 Simple Chatbot CLI")
	fmt.Println("Ketik 'exit' untuk keluar.")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("You: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		if input == "exit" {
			fmt.Println("🤖 Bye! Senang ngobrol sama kamu.")
			break
		}

		// Respon sederhana
		switch {
		case strings.Contains(input, "halo"), strings.Contains(input, "hai"):
			fmt.Println("Bot: Halo juga! Apa kabar?")
		case strings.Contains(input, "baik"):
			fmt.Println("Bot: Syukurlah! Semoga harimu menyenangkan.")
		case strings.Contains(input, "siapa kamu"):
			fmt.Println("Bot: Aku chatbot sederhana buatan Vinn145 😎")
		case strings.Contains(input, "thanks"), strings.Contains(input, "makasih"):
			fmt.Println("Bot: Sama-sama! 🤝")
		default:
			fmt.Println("Bot: Maaf, aku belum ngerti itu.")
		}
	}
}

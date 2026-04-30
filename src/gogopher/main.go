package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":7070")
	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	fmt.Println("Gopher server listening on :7070")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	selector, err := reader.ReadString('\n')
	if err != nil {
		log.Println("Error reading:", err)
		return
	}

	selector = strings.TrimSpace(selector)

	log.Printf("Client requested: %q", selector)
	if selector == "" || selector == "/" {
		sendRootMenu(conn)
	} else if selector == "/about" {
		sendAboutPage(conn)
	} else {
		conn.Write([]byte("3Not found\t\t\t\r\n.\r\n"))
	}
	conn.Write([]byte("You requested:" + selector + "\r\n"))
}

func sendRootMenu(conn net.Conn) {
	menu := "Welcome to me gopher server 🦔 \t\t\t\r\n" +
		"iAvailable paths: \r\n" +
		"1\t\t\t/🕳️about\tabout\tthis\tserver\r\n" +
		".\r\n"
	conn.Write([]byte(menu))
}

func sendAboutPage(conn net.Conn) {
	content := "iAbout This Server\t\t\t\r\n" +
		"i\t\t\t\r\n" +
		"i 🕳️ a simple server🦨\t\t\t\r\n" +
		"i 🕳️ written in Go\t\t\t\r\n" +
		"i  🕳️ by a middle aged woman\t\t\t\r\n" +
		"i  🕳️ whose front yard is\t\t\t\r\n" +
		"i  🕳️ infested with mysterious holes in Toronto\t\t\t\r\n  🕳️ " +
		"i 🦨 \t\t\t\r\n" +
		"1[Back to home]\t/\tlocalhost:\t7070\r\n" +
		".\r\n"

	conn.Write([]byte(content))
}

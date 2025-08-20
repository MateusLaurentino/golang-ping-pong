package main

import (
	"fmt"
	"time"
)

const PAUSA_ENTRE_SONS = 500.0

func AdicionarSom(c chan string, som string) {
	for {
		c <- som
	}
}

func ImprimirSom(c chan string) {
	for {
		msg := <-c
		fmt.Println(msg)
		time.Sleep(time.Millisecond * time.Duration(PAUSA_ENTRE_SONS))
	}

}

func main() {
	pingpong := make(chan string)

	go AdicionarSom(pingpong, "ping")
	go AdicionarSom(pingpong, "pong")
	go ImprimirSom(pingpong)

	var escrevendo string
	fmt.Scanln(&escrevendo)
}

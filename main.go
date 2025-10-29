 	package main

import "fmt"

func main() {
	var chPar, chImpar, chDone chan bool
	chPar = make(chan bool)
	chImpar = make(chan bool)
	chDone = make(chan bool)

	go FuncaoPar(chPar, chImpar, chDone)
	go FuncaoImpar(chPar, chImpar, chDone)
	chPar <- true
	<-chDone
	<-chDone
}

func FuncaoPar(chPar, chImpar, chDone chan bool) {
	for i := 0; i <= 10; i += 2 {
		<-chPar
		fmt.Println(i)
		chImpar <- true
	}
	chDone <- true

}
func FuncaoImpar(chPar, chImpar, chDone chan bool) {

	for i := 1; i <= 10; i += 2 {
		<-chImpar
		fmt.Println(i)
		chPar <- true
	}
	<-chImpar
	chDone <- true

}

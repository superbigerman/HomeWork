package main

import (
	"fmt"
	"log"
	"os"
)

type ProducerFunc func()

func (f ProducerFunc) Produce() {

	content, err := os.ReadFile("file-txt.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(content))
}

type Producer interface {
	Produce()
}

type Preseter interface {
	Present()
}
type Presentation struct {
	producer Producer
}

func NewPresentation(producer Producer) Preseter {
	return &Presentation{producer: producer}
}
func (p *Presentation) Present() {
	fmt.Print("Presentation result:")
	p.producer.Produce()
}

func main() {
	producerFunc := ProducerFunc(func() {})

	presenter := NewPresentation(producerFunc)

	presenter.Present()

}

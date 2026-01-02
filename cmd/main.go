package main

import "fmt"

type Item struct {
	Nome string
	Prox *Item
	Prev *Item
}

type ListaDupla struct {
	Head *Item
	Tail *Item
}

func NewListaDupla() *ListaDupla {
	return &ListaDupla{}
}

func NewItem(data string, l *ListaDupla) *Item {
	item := &Item{Nome: data}

	if l.Head == nil {
		l.Head = item
		l.Tail = item
		return item
	}

	item.Prev = l.Tail
	l.Tail.Prox = item
	l.Tail = item

	return item
}

func NewItemAt(data string, l *ListaDupla, idx int) *Item {
	if idx == 0 {
		item := &Item{Nome: data, Prox: l.Head}
		if l.Head != nil {
			l.Head.Prev = item
		} else {
			l.Tail = item
		}
		l.Head = item
		return item
	}

	prev := GetAt(idx-1, l)
	if prev == nil {
		return nil
	}

	next := prev.Prox
	item := &Item{
		Nome: data,
		Prox: next,
		Prev: prev,
	}

	prev.Prox = item
	if next != nil {
		next.Prev = item
	} else {
		l.Tail = item
	}

	return item
}

func GetAt(idx int, l *ListaDupla) *Item {
	crt := l.Head
	i := 0

	for crt != nil && i < idx {
		crt = crt.Prox
		i++
	}
	return crt
}

func Print(l *ListaDupla) {
	for crt := l.Head; crt != nil; crt = crt.Prox {
		fmt.Println(crt.Nome)
	}
}

func Delete(idx int, l *ListaDupla) {
	crt := GetAt(idx, l)
	if crt == nil {
		return
	}
	if crt.Prev == nil {
		l.Head = crt.Prox
	} else {
		crt.Prev.Prox = crt.Prox
	}

	if crt.Prox == nil {
		l.Tail = crt.Prev
	} else {
		crt.Prox.Prev = crt.Prev
	}

	crt.Prox = nil
	crt.Prev = nil
}

func main() {
	lista := NewListaDupla()

	NewItem("Primeiro", lista)
	NewItem("Segundo", lista)
	NewItem("Terceiro", lista)
	NewItemAt("No meio", lista, 1)

	Print(lista)
}

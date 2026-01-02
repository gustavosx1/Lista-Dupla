package main

import "testing"

func TestListaInsert(t *testing.T) {
	l := NewListaDupla()
	dt := "primeiro"
	dt2 := "segundo"
	dt3 := "terceiro"
	dt4 := "meio"

	NewItem(dt, l)
	NewItem(dt2, l)
	NewItem(dt3, l)

	if GetAt(1, l).Nome != dt2 || GetAt(2, l) == nil {
		t.Errorf("Erro, esperava valor: %v Actual: %v", dt2, GetAt(2, l).Nome)
	}

	NewItemAt(dt4, l, 2)

	if GetAt(2, l).Nome != dt4 || GetAt(2, l) == nil {
		t.Errorf("Erro, esperava valor: %v Actual: %v", dt2, GetAt(2, l).Nome)
	}
}

func TestDelete(t *testing.T) {
	l := NewListaDupla()
	dt := "primeiro"
	dt2 := "segundo"
	dt3 := "terceiro"

	NewItem(dt, l)
	NewItem(dt2, l)
	NewItem(dt3, l)

	if GetAt(1, l).Nome != dt2 || GetAt(1, l) == nil {
		t.Errorf("Erro, esperava valor: %v Actual: %v", dt2, GetAt(1, l).Nome)
	}

	Delete(1, l)

	if GetAt(1, l).Nome != dt3 || GetAt(1, l) == nil {
		t.Errorf("Erro 2, esperava valor: %v Actual: %v", dt2, GetAt(1, l).Nome)
	}
}

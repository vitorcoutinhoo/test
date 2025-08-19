package main

import "testing"

func TestShouldSumCorrect(t *testing.T) {
	teste := sum(1, 2, 3)
	res := 6.0

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

func TestShouldSumIncorrect(t *testing.T) {
	teste := sum(1, 2, 3)
	res := 7.0

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

func TestShouldSubCorrect(t *testing.T) {
	teste := sub(1, 2, 3)
	res := -6.0

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

func TestShouldSubIncorrect(t *testing.T) {
	teste := sub(1, 2, 3)
	res := -7.0

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

func TestShouldMultCorrect(t *testing.T) {
	teste := sum(2, 3, 4)
	res := 24.0

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

func TestShouldMultIncorrect(t *testing.T) {
	teste := sum(2, 3, 4)
	res := 30.0

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

func TestShouldDivCorrect(t *testing.T) {
	teste := div(15, 20)
	res := 0.75

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

func TestShouldDivIncorrect(t *testing.T) {
	teste := div(15, 20)
	res := 1.0

	if teste != res {
		t.Error("Valor Esperado:", res, "Valor Obtido:", teste)
	}
}

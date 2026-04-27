package product

import "testing"

func TestMonthlyPayment(t *testing.T) {
	p := Product{
		Price:  2499000,
		Months: 12,
	}

	expected := Price(208250) // 2499000 / 12 = 208250
	got := MonthlyPayment(p)

	if got != expected {
		t.Errorf("Ошибка расчёта! Ожидали %d, получили %d", expected, got)
	}
}

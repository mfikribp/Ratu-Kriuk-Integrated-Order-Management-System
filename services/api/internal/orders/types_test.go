package orders

import "testing"

func TestOrderStatusStateMachine(t *testing.T) {
	if !IsValidStatus("Diproses") || IsValidStatus("Unknown") {
		t.Fatalf("unexpected IsValidStatus result")
	}

	valid := [][2]string{
		{"Diproses", "Dikemas"},
		{"Diproses", "Dibatalkan"},
		{"Dikemas", "Dikirim"},
		{"Dikemas", "Dibatalkan"},
		{"Dikirim", "Selesai"},
		{"Dikirim", "Dibatalkan"},
	}
	for _, tc := range valid {
		if !CanTransition(tc[0], tc[1]) {
			t.Errorf("expected transition %s -> %s to be allowed", tc[0], tc[1])
		}
	}

	invalid := [][2]string{
		{"Diproses", "Selesai"},
		{"Diproses", "Diproses"},
		{"Selesai", "Diproses"},
		{"Dibatalkan", "Diproses"},
		{"Dikemas", "Diproses"},
	}
	for _, tc := range invalid {
		if CanTransition(tc[0], tc[1]) {
			t.Errorf("expected transition %s -> %s to be rejected", tc[0], tc[1])
		}
	}
}

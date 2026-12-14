package controllers

import "testing"

func TestCalculateDepositTotal(t *testing.T) {
	got := calculateDepositTotal(2, 3000)
	if got != 6000 {
		t.Fatalf("expected 6000, got %d", got)
	}
}

func TestCalculateDepositTotalDecimal(t *testing.T) {
	got := calculateDepositTotal(1.5, 2000)
	if got != 3000 {
		t.Fatalf("expected 3000, got %d", got)
	}
}

func TestParseDepositIDValid(t *testing.T) {
	got, err := parseDepositID("9")
	if err != nil {
		t.Fatal(err)
	}
	if got != 9 {
		t.Fatalf("expected 9, got %d", got)
	}
}

func TestParseDepositIDInvalid(t *testing.T) {
	for _, id := range []string{"abc", "0", "-1"} {
		_, err := parseDepositID(id)
		if err == nil {
			t.Errorf("expected error for ID %s", id)
		}
	}
}

func TestParseWithdrawalIDValid(t *testing.T) {
	got, err := parseWithdrawalID("5")
	if err != nil {
		t.Fatal(err)
	}
	if got != 5 {
		t.Fatalf("expected 5, got %d", got)
	}
}

func TestParseWithdrawalIDInvalid(t *testing.T) {
	for _, id := range []string{"abc", "0", "-1"} {
		_, err := parseWithdrawalID(id)
		if err == nil {
			t.Errorf("expected error for ID %s", id)
		}
	}
}

package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestModelTableNames(t *testing.T) {
	tests := []struct {
		name  string
		model interface{ TableName() string }
		want  string
	}{
		{"User", User{}, "users"},
		{"Customer", Customer{}, "customers"},
		{"WasteType", WasteType{}, "waste_types"},
		{"Deposit", Deposit{}, "deposits"},
		{"Withdrawal", Withdrawal{}, "withdrawals"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.model.TableName(); got != tt.want {
				t.Errorf("expected %s, got %s", tt.want, got)
			}
		})
	}
}

func TestCustomerRelationships(t *testing.T) {
	customer := Customer{
		Deposits:    []Deposit{{ID: 1}},
		Withdrawals: []Withdrawal{{ID: 2}},
	}

	if len(customer.Deposits) != 1 {
		t.Error("customer deposit relationship failed")
	}

	if len(customer.Withdrawals) != 1 {
		t.Error("customer withdrawal relationship failed")
	}
}

func TestWasteTypeRelationship(t *testing.T) {
	waste := WasteType{
		Deposits: []Deposit{{ID: 1}},
	}

	if len(waste.Deposits) != 1 {
		t.Error("waste type deposit relationship failed")
	}
}

func TestDepositRelationships(t *testing.T) {
	deposit := Deposit{
		Customer:  Customer{ID: 1},
		WasteType: WasteType{ID: 2},
	}

	if deposit.Customer.ID != 1 {
		t.Error("deposit customer relationship failed")
	}

	if deposit.WasteType.ID != 2 {
		t.Error("deposit waste type relationship failed")
	}
}

func TestWithdrawalCustomerRelationship(t *testing.T) {
	withdrawal := Withdrawal{
		Customer: Customer{ID: 1},
	}

	if withdrawal.Customer.ID != 1 {
		t.Error("withdrawal customer relationship failed")
	}
}

func TestUserPasswordHashHidden(t *testing.T) {
	user := User{
		ID:           1,
		Name:         "Nayla",
		Email:        "nayla@example.com",
		PasswordHash: "secret-hash",
	}

	data, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(data), "secret-hash") {
		t.Error("password hash must not appear in JSON")
	}
}

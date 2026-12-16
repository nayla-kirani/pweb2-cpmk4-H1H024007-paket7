package requests

import (
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestWithdrawalRequestValidation(t *testing.T) {
	validate := validator.New()

	tests := []struct {
		name    string
		request WithdrawalRequest
		wantErr bool
	}{
		{
			name: "valid withdrawal",
			request: WithdrawalRequest{
				CustomerID: 1,
				Nominal:    5000,
				Tanggal:    "2026-12-16",
			},
			wantErr: false,
		},
		{
			name: "zero nominal",
			request: WithdrawalRequest{
				CustomerID: 1,
				Nominal:    0,
				Tanggal:    "2026-12-16",
			},
			wantErr: true,
		},
		{
			name: "negative nominal",
			request: WithdrawalRequest{
				CustomerID: 1,
				Nominal:    -1000,
				Tanggal:    "2026-12-16",
			},
			wantErr: true,
		},
		{
			name: "zero customer ID",
			request: WithdrawalRequest{
				CustomerID: 0,
				Nominal:    5000,
				Tanggal:    "2026-12-16",
			},
			wantErr: true,
		},
		{
			name: "invalid date",
			request: WithdrawalRequest{
				CustomerID: 1,
				Nominal:    5000,
				Tanggal:    "16-12-2026",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.Struct(tt.request)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error: %v, got: %v",
					tt.wantErr, err)
			}
		})
	}
}

func TestWithdrawalPatchRequestValidation(t *testing.T) {
	validate := validator.New()

	zero := int64(0)
	negative := int64(-1000)
	valid := int64(5000)

	tests := []struct {
		name    string
		request WithdrawalPatchRequest
		wantErr bool
	}{
		{
			name: "valid nominal",
			request: WithdrawalPatchRequest{
				Nominal: &valid,
			},
			wantErr: false,
		},
		{
			name: "zero nominal",
			request: WithdrawalPatchRequest{
				Nominal: &zero,
			},
			wantErr: true,
		},
		{
			name: "negative nominal",
			request: WithdrawalPatchRequest{
				Nominal: &negative,
			},
			wantErr: true,
		},
		{
			name:    "empty patch",
			request: WithdrawalPatchRequest{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.Struct(tt.request)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error: %v, got: %v",
					tt.wantErr, err)
			}
		})
	}
}

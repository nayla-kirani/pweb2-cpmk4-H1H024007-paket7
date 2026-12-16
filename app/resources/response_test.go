package resources

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestSuccessResponse(t *testing.T) {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return Success(c, 201, "Data berhasil dibuat",
			map[string]any{"id": 1},
			fiber.Map{"page": 1},
		)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if body["success"] != true {
		t.Error("expected success true")
	}
	if body["message"] != "Data berhasil dibuat" {
		t.Error("unexpected message")
	}
	if body["data"] == nil || body["meta"] == nil {
		t.Error("expected data and meta in response")
	}
}

func TestSuccessResponseWithoutOptionalFields(t *testing.T) {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return Success(c, 200, "Berhasil", nil, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if body["success"] != true {
		t.Error("expected success true")
	}
	if _, exists := body["data"]; exists {
		t.Error("data should not exist")
	}
	if _, exists := body["meta"]; exists {
		t.Error("meta should not exist")
	}
}

func TestFailureResponse(t *testing.T) {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return Failure(c, 422, "Validasi gagal",
			fiber.Map{"nominal": "Nominal tidak valid"},
		)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 422 {
		t.Fatalf("expected status 422, got %d", resp.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if body["success"] != false {
		t.Error("expected success false")
	}
	if body["message"] != "Validasi gagal" {
		t.Error("unexpected message")
	}
	if body["errors"] == nil {
		t.Error("expected errors in response")
	}
}

func TestFailureResponseWithoutDetails(t *testing.T) {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return Failure(c, 500, "Terjadi kesalahan", nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if body["success"] != false {
		t.Error("expected success false")
	}
	if _, exists := body["errors"]; exists {
		t.Error("errors should not exist")
	}
}

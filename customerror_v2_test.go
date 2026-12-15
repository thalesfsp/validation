package validation_test

import (
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/thalesfsp/validation"
)

type v2Sample struct {
	Name string `validate:"required,min=2"`
}

func TestValidate_CustomErrorV2(t *testing.T) {
	// Positive: valid struct returns nil.
	err := validation.Validate(v2Sample{Name: "ok"})
	if err != nil {
		t.Fatalf("expected nil error for valid struct, got %v", err)
	}

	// Negative: invalid struct returns a customerror/v2 error implementing slog.LogValuer.
	err = validation.Validate(v2Sample{Name: ""})
	if err == nil {
		t.Fatal("expected validation error for empty Name, got nil")
	}

	if !strings.Contains(err.Error(), "invalid struct") {
		t.Fatalf("expected error containing 'invalid struct', got %q", err.Error())
	}

	var lv slog.LogValuer
	if !errors.As(err, &lv) {
		t.Fatalf("returned error must implement slog.LogValuer from customerror/v2, got %T", err)
	}

	if lv.LogValue().Kind() != slog.KindGroup {
		t.Fatalf("expected slog.KindGroup, got %v", lv.LogValue().Kind())
	}
}

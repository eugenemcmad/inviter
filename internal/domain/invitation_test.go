package domain

import "testing"

func TestValidateMaxUses(t *testing.T) {
	t.Parallel()
	if err := ValidateMaxUses(1); err != nil {
		t.Fatal(err)
	}
	if err := ValidateMaxUses(1000); err != nil {
		t.Fatal(err)
	}
	if err := ValidateMaxUses(0); err == nil {
		t.Fatal("want error")
	}
	if err := ValidateMaxUses(1001); err == nil {
		t.Fatal("want error")
	}
}

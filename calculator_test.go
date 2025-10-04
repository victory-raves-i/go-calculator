package calculator

import "testing"

func TestAdd(t *testing.T) {

	result := Add(2, 3)
	expected := 5

	if result != expected {
		t.Errorf("Add(2, 3) = %d; expected %d", result, expected)
	}

}

func TestDivide(t *testing.T) {
	tests := []struct {
		name     string
		a        int
		b        int
		expected int
		hasError bool
	}{
		{"normal", 6, 3, 2, false},
		{"divided by zero", 10, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Divide(tt.a, tt.b)

			if tt.hasError {
				if err == nil {
					t.Errorf("%s: expected error but got none", tt.name)
				}
			} else {
				if err != nil {
					t.Errorf("%s: unexpected error: %v", tt.name, err)
				}
				if result != tt.expected {
					t.Errorf("%s: got %d, expected %d", tt.name, result, tt.expected)
				}
			}
		})
	}
}

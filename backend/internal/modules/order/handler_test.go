package order

import "testing"

func TestValidateCheckout(t *testing.T) {
	for _, input := range [][]requestItem{nil, {{"1", 0}}, {{"2", -1}}, {{"2", 1}, {"2", 2}}, {{"0", 1}}} {
		if _, ok := validate(input); ok {
			t.Errorf("accepted %v", input)
		}
	}
	lines, ok := validate([]requestItem{{"12", 2}, {"3", 1}})
	if !ok || lines[0] != (line{3, 1}) || lines[1] != (line{12, 2}) {
		t.Fatal("unexpected lock order or quantity")
	}
}

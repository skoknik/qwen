package jsinterp

import "testing"

func TestCallFunctionTransform(t *testing.T) {
	code := `
	var dec = function(a) {
		var b = a.split("");
		b.reverse();
		b.splice(0, 2);
		var c = b[0];
		b[0] = b[b.length - 1];
		b[b.length - 1] = c;
		return b.join("");
	};
	`
	js := New(code)
	res, err := js.CallFunction("dec", "abcdef")
	if err != nil {
		t.Fatalf("CallFunction: %v", err)
	}
	// reverse("abcdef") = "fedcba" -> splice(0,2) = "dcba" -> swap(0,3) = "acbd"
	if res != "acbd" {
		t.Fatalf("got %v, want acbd", res)
	}
}

func TestArithmeticAndSlice(t *testing.T) {
	code := `function calc(x, y) { var z = (x + y) * 2; return z - 3; }`
	js := New(code)
	res, err := js.CallFunction("calc", 5, 4)
	if err != nil {
		t.Fatalf("calc: %v", err)
	}
	if res != int64(15) {
		t.Fatalf("got %v, want 15", res)
	}
}

package object

import "testing"

func TestStringHashKey(t *testing.T) {
	hello1 := &String{Value: "Hello World"}
	hello2 := &String{Value: "Hello World"}
	diff1 := &String{Value: "My name is johnny"}
	diff2 := &String{Value: "My name is johnny"}

	if hello1.HashKey() != hello2.HashKey() {
		t.Errorf("strings with same content have different hash keys")
	}

	if diff1.HashKey() != diff2.HashKey() {
		t.Errorf("strings with same content have different hash keys")
	}

	if hello1.HashKey() == diff1.HashKey() {
		t.Errorf("strings with diffrent content have same hash keys")
	}
}

func TestBooleanHashKey(t *testing.T) {
	truth1 := &Boolean{Value: true}
	truth2 := &Boolean{Value: true}
	deceit1 := &Boolean{Value: false}
	deceit2 := &Boolean{Value: false}

	if truth1.HashKey() != truth2.HashKey() {
		t.Errorf("bools with same content have different hash keys")
	}

	if deceit1.HashKey() != deceit2.HashKey() {
		t.Errorf("bools with same content have different hash keys")
	}

	if truth1.HashKey() == deceit1.HashKey() {
		t.Errorf("bools with diffrent content have same hash keys")
	}
}

func TestIntegerHashKey(t *testing.T) {
	one1 := &Integer{Value: 1}
	one2 := &Integer{Value: 1}
	meaningOfLife := &Integer{Value: 42}
	meanningOfLife1 := &Integer{Value: 42}

	if one1.HashKey() != one2.HashKey() {
		t.Errorf("integers with same content have different hash keys")
	}

	if meaningOfLife.HashKey() != meanningOfLife1.HashKey() {
		t.Errorf("integers with same content have different hash keys")
	}

	if meanningOfLife1.HashKey() == one1.HashKey() {
		t.Errorf("integers with diffrent content have same hash keys")
	}
}

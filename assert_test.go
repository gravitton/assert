package assert_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
	"unsafe"

	. "github.com/gravitton/assert"
)

func TestFail(t *testing.T) {
	tt := newLogger()
	if Fail(tt, "custom failure") {
		t.Errorf("Fail should return false")
	}
	if tt.LastError != "custom failure" {
		t.Errorf("Fail should report message, got: %s", tt.LastError)
	}
}

func TestAssert(t *testing.T) {
	testAssert(t, true, true)
	testAssert(t, false, false)
}

func TestEqual(t *testing.T) {
	t.Run("strings", func(t *testing.T) {
		testEqual(t, "Hello World", "Hello World", true)
		testEqual(t, "Hello World", "Hello World!", false)
		testEqual[testType](t, "A", "A", true)
		testEqual(t, []byte("Hello World"), []byte("Hello World"), true)
	})
	t.Run("numbers", func(t *testing.T) {
		testEqual(t, 123, 123, true)
		testEqual(t, 123.5, 123.5, true)
		testEqual(t, 123.5, 123.5000000001, false)
		testEqual(t, 123.5, 123, false)
		testEqual(t, int32(123), int32(123), true)
		testEqual(t, uint64(123), uint64(123), true)
	})
	t.Run("structs", func(t *testing.T) {
		testEqual(t, testStruct{1, "a"}, testStruct{1, "a"}, true)
		testEqual(t, &testStruct{1, "a"}, &testStruct{1, "a"}, true)
	})
	t.Run("pointers", func(t *testing.T) {
		p := ptr(1)
		testEqual(t, p, p, true)
		testEqual(t, ptr(1), ptr(1), true)
		testEqual(t, (*int)(nil), ptr(1), false)
		testEqual(t, (*int)(nil), (*int)(nil), true)
	})
	t.Run("slices", func(t *testing.T) {
		s := []int{1, 2}
		testEqual(t, s, s, true)
		testEqual(t, s, s[:], true)
		testEqual(t, s, s[:1], false)
		testEqual(t, &s, &s, true)

		testEqual(t, []int{1, 2, 3}, []int{1, 2, 3}, true)
		testEqual(t, []int{1, 2, 3}, []int{1, 2}, false)
		testEqual(t, &[]int{1, 2, 3}, &[]int{1, 2, 3}, true)
		testEqual(t, &[]int{1, 2, 3}, &[]int{1, 2}, false)
	})
	t.Run("maps", func(t *testing.T) {
		m := map[string]int{"a": 1}
		testEqual(t, m, m, true)
		testEqual(t, map[string]int{"a": 1}, map[string]int{"a": 1}, true)
	})
	t.Run("functions", func(t *testing.T) {
		f := func() {}

		testEqual(t, (func())(nil), (func())(nil), true)
		testEqual(t, f, f, false)
		testEqual(t, f, nil, false)
		testEqual[any](t, 1, f, false)
		testEqual(t, testFuncStruct{f}, testFuncStruct{f}, false)
		testEqual(t, testFuncStruct{}, testFuncStruct{}, true)
	})
}

func TestEqualDelta(t *testing.T) {
	t.Run("integers", func(t *testing.T) {
		testEqualDelta(t, 123, 123, 0, true)
		testEqualDelta(t, 123, 125, 2, true)
		testEqualDelta(t, 123, 125, 1, false)
		testEqualDelta(t, -10, -15, 5, true)
		testEqualDelta(t, -10, -15, 4, false)
		testEqualDelta[uint32](t, 123, 125, 3, true)
		testEqualDelta[uintptr](t, 10, 12, 2, true)
	})
	t.Run("integer bounds", func(t *testing.T) {
		testEqualDelta[uint64](t, 1<<60, 1<<60+1, 0, false)
		testEqualDelta[uint64](t, 1<<60, 1<<60+1, 1, true)
		testEqualDelta[int64](t, math.MaxInt64, math.MinInt64, math.MaxInt64, false)
		testEqualDelta[int8](t, 127, -128, 127, false)
	})
	t.Run("floats", func(t *testing.T) {
		testEqualDelta(t, 123.0, 123.00001, 0.0001, true)
		testEqualDelta(t, 123.0, 123.00001, 0.000001, false)
	})
	t.Run("NaN and infinity", func(t *testing.T) {
		testEqualDelta(t, math.NaN(), math.NaN(), 1000, true)
		testEqualDelta(t, math.NaN(), 1, 1000, false)
		testEqualDelta(t, 2, math.NaN(), 1000, false)
		testEqualDelta(t, math.Inf(1), math.Inf(1), 1.0, true)
		testEqualDelta(t, math.Inf(1), math.Inf(-1), 1.0, false)
	})
	t.Run("durations", func(t *testing.T) {
		testEqualDelta(t, time.Millisecond*100, time.Millisecond*120, time.Millisecond*50, true)
	})
	t.Run("invalid delta", func(t *testing.T) {
		testEqualDeltaInvalid(t, 1, 2, -1)
		testEqualDeltaInvalid(t, 1.0, 2.0, math.NaN())
	})
}

func TestNil(t *testing.T) {
	t.Run("untyped nil", func(t *testing.T) {
		testNil(t, nil, true)
	})
	t.Run("typed nil", func(t *testing.T) {
		var p *int
		var s []int
		var m map[string]int
		var c chan int
		var f func()
		var e error

		testNil(t, p, true)
		testNil(t, s, true)
		testNil(t, m, true)
		testNil(t, c, true)
		testNil(t, f, true)
		testNil(t, e, true)
		testNil(t, unsafe.Pointer(nil), true)
	})
	t.Run("non-nil", func(t *testing.T) {
		testNil(t, unsafe.Pointer(ptr(1)), false)
		testNil(t, ptr(1), false)
		testNil(t, []int{}, false)
		testNil(t, map[string]int{}, false)
		testNil(t, 0, false)
		testNil(t, "", false)
		testNil(t, testStruct{}, false)
	})
}

func TestZero(t *testing.T) {
	t.Run("basic types", func(t *testing.T) {
		testZero(t, nil, true)
		testZero(t, 0, true)
		testZero(t, 1, false)
		testZero(t, math.Copysign(0, -1), true)
		testZero(t, "", true)
		testZero(t, "a", false)
		testZero(t, false, true)
	})
	t.Run("composite types", func(t *testing.T) {
		testZero(t, testStruct{}, true)
		testZero(t, testStruct{b: "a"}, false)
		testZero(t, [2]int{}, true)
		testZero(t, [2]int{0, 1}, false)
	})
	t.Run("references", func(t *testing.T) {
		var e error = (*testPtrErr)(nil)

		testZero(t, (*int)(nil), true)
		testZero(t, ptr(0), false)
		testZero(t, []int(nil), true)
		testZero(t, []int{}, false)
		testZero(t, map[string]int(nil), true)
		testZero(t, map[string]int{}, false)
		testZero(t, e, true)
	})
	t.Run("IsZero method", func(t *testing.T) {
		testZero(t, testQuantity{}, true)
		testZero(t, testQuantity{unit: "kg"}, true)
		testZero(t, testQuantity{value: 1}, false)
		testZero(t, &testQuantity{unit: "kg"}, false)
		testZero(t, &testQuantity{value: 1}, false)
		testZero(t, (*testQuantity)(nil), true)
		testZero(t, &time.Time{}, false)
		testZero(t, time.Time{}, true)
		testZero(t, time.Unix(0, 0), false)
		testZero(t, time.Time{}.In(time.FixedZone("CET", 3600)), true)
		testZero(t, struct {
			time.Time
			X int
		}{X: 1}, true)
	})
}

func TestSame(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		v := 1

		testSameInvalid(t, "Hello World", "Hello World")
		testSameInvalid(t, 123, 123)
		testSameInvalid[any](t, nil, nil)
		testSameInvalid(t, v, v)
		testSameInvalid[any](t, &v, 5)
		testSameInvalid[any](t, 5, &v)
	})
	t.Run("pointers", func(t *testing.T) {
		v := 1
		p := &v

		testSame(t, &v, &v, true)
		testSame(t, p, &v, true)
		testSame(t, p, p, true)
		testSame(t, ptr(v), ptr(v), false)
		testSame(t, (*int)(nil), (*int)(nil), true)
		testSame[any](t, (*int)(nil), (*int64)(nil), false)
	})
	t.Run("slices", func(t *testing.T) {
		s := []int{1, 2}

		testSame(t, s, s, true)
		testSame(t, s, s[:], true)
		testSame(t, s, s[:0], false)
		testSame(t, s, s[:1], false)
		testSame(t, s[:1], s[:1], true)
		testSame(t, s, s[1:], false)
		testSame(t, &s, &s, true)
		testSame(t, []int{1, 2}, []int{1, 2}, false)
		testSame(t, []byte("Hello World"), []byte("Hello World"), false)
		testSame(t, []int(nil), []int(nil), true)
	})
	t.Run("maps", func(t *testing.T) {
		m := map[string]int{"a": 1}

		testSame(t, m, m, true)
		testSame(t, map[string]int{"a": 1}, map[string]int{"a": 1}, false)
		testSame(t, map[string]int(nil), map[string]int(nil), true)
	})
	t.Run("types", func(t *testing.T) {
		var pair struct{ A int }

		testSame[any](t, &pair, &pair.A, false)
		testSame[any](t, &pair, &pair, true)
	})
}

func TestGreater(t *testing.T) {
	t.Run("integers", func(t *testing.T) {
		testOrder(t, Greater, "Greater", 2, 1, true)
		testOrder(t, Greater, "Greater", 1, 1, false)
		testOrder(t, Greater, "Greater", 0, 1, false)
		testOrder(t, Greater, "Greater", -1, -2, true)
		testOrder[uint32](t, Greater, "Greater", 5, 3, true)
	})
	t.Run("floats", func(t *testing.T) {
		testOrder[float64](t, Greater, "Greater", 1.1, 1.0, true)
		testOrder[float64](t, Greater, "Greater", 1.0, 1.0, false)
		testOrder(t, Greater, "Greater", math.NaN(), 1.0, false)
		testOrder(t, Greater, "Greater", 1.0, math.NaN(), false)
	})
	t.Run("strings", func(t *testing.T) {
		testOrder(t, Greater, "Greater", "b", "a", true)
		testOrder(t, Greater, "Greater", "a", "b", false)
	})
}

func TestGreaterOrEqual(t *testing.T) {
	t.Run("integers", func(t *testing.T) {
		testOrder(t, GreaterOrEqual, "GreaterOrEqual", 2, 1, true)
		testOrder(t, GreaterOrEqual, "GreaterOrEqual", 1, 1, true)
		testOrder(t, GreaterOrEqual, "GreaterOrEqual", 0, 1, false)
		testOrder(t, GreaterOrEqual, "GreaterOrEqual", -1, -2, true)
	})
	t.Run("floats", func(t *testing.T) {
		testOrder[float64](t, GreaterOrEqual, "GreaterOrEqual", 1.0, 1.0, true)
		testOrder[float64](t, GreaterOrEqual, "GreaterOrEqual", 0.9, 1.0, false)
		testOrder(t, GreaterOrEqual, "GreaterOrEqual", math.NaN(), math.NaN(), false)
	})
}

func TestLess(t *testing.T) {
	t.Run("integers", func(t *testing.T) {
		testOrder(t, Less, "Less", 1, 2, true)
		testOrder(t, Less, "Less", 1, 1, false)
		testOrder(t, Less, "Less", 2, 1, false)
		testOrder(t, Less, "Less", -2, -1, true)
		testOrder[uint32](t, Less, "Less", 3, 5, true)
	})
	t.Run("floats", func(t *testing.T) {
		testOrder[float64](t, Less, "Less", 1.0, 1.1, true)
		testOrder[float64](t, Less, "Less", 1.0, 1.0, false)
		testOrder(t, Less, "Less", math.NaN(), 1.0, false)
	})
	t.Run("strings", func(t *testing.T) {
		testOrder(t, Less, "Less", "a", "b", true)
		testOrder[testType](t, Less, "Less", "b", "a", false)
	})
}

func TestLessOrEqual(t *testing.T) {
	t.Run("integers", func(t *testing.T) {
		testOrder(t, LessOrEqual, "LessOrEqual", 1, 2, true)
		testOrder(t, LessOrEqual, "LessOrEqual", 1, 1, true)
		testOrder(t, LessOrEqual, "LessOrEqual", 2, 1, false)
		testOrder(t, LessOrEqual, "LessOrEqual", -2, -1, true)
	})
	t.Run("floats", func(t *testing.T) {
		testOrder[float64](t, LessOrEqual, "LessOrEqual", 1.0, 1.0, true)
		testOrder[float64](t, LessOrEqual, "LessOrEqual", 1.1, 1.0, false)
		testOrder(t, LessOrEqual, "LessOrEqual", 1.0, math.NaN(), false)
	})
}

func TestLength(t *testing.T) {
	t.Run("strings", func(t *testing.T) {
		testLength(t, "Hello", 5, true)
	})
	t.Run("slices", func(t *testing.T) {
		testLength(t, []int{}, 0, true)
		testLength(t, []int{1, 2, 3}, 3, true)
		testLength(t, []int{1, 2, 3}, 2, false)
		testLength(t, []int(nil), 0, true)
	})
	t.Run("arrays", func(t *testing.T) {
		testLength(t, [2]int{1, 2}, 2, true)
		testLength(t, &[3]int{1, 2, 3}, 3, true)
		testLength(t, (*[2]int)(nil), 2, true)
	})
	t.Run("maps", func(t *testing.T) {
		testLength(t, map[string]bool{"a": true, "b": false}, 2, true)
		testLength(t, map[string]int(nil), 0, true)
	})
	t.Run("channels", func(t *testing.T) {
		testLength(t, bufferedChan(3), 3, true)
		testLength(t, (chan int)(nil), 0, true)
	})
	t.Run("invalid", func(t *testing.T) {
		testLength(t, ptr(1), 1, false)
		testLength(t, 5, 1, false)
		testLength[any](t, nil, 0, false)
	})
}

func TestEmpty(t *testing.T) {
	t.Run("strings", func(t *testing.T) {
		testEmpty(t, "", true)
		testEmpty(t, "a", false)
	})
	t.Run("slices", func(t *testing.T) {
		testEmpty(t, []int{}, true)
		testEmpty(t, []int{1}, false)
		testEmpty(t, []int(nil), true)
	})
	t.Run("arrays", func(t *testing.T) {
		testEmpty(t, &[0]int{}, true)
		testEmpty(t, &[1]int{}, false)
	})
	t.Run("maps", func(t *testing.T) {
		testEmpty(t, map[string]bool{}, true)
		testEmpty(t, map[string]bool{"a": true}, false)
		testEmpty(t, map[string]int(nil), true)
	})
	t.Run("channels", func(t *testing.T) {
		testEmpty(t, (chan int)(nil), true)
		testEmpty(t, bufferedChan(0), true)
		testEmpty(t, bufferedChan(1), false)
	})
	t.Run("invalid", func(t *testing.T) {
		tt := newLogger()
		if Empty(tt, 5) {
			t.Errorf("Empty(5) should return false: %s", tt.LastError)
		}

		tt = newLogger()
		if NotEmpty(tt, 5) {
			t.Errorf("NotEmpty(5) should return false: %s", tt.LastError)
		}
	})
}

func TestContains(t *testing.T) {
	t.Run("strings", func(t *testing.T) {
		testContains(t, "Hello", "e", true)
		testContains(t, testType("Hello"), testType("e"), true)
	})
	t.Run("slices", func(t *testing.T) {
		testContains(t, []int{}, 0, false)
		testContains(t, []int{1, 2, 3}, 2, true)
		testContains(t, []int{1, 2, 3}, 4, false)
		testContains(t, []testType{"a"}, testType("a"), true)
	})
	t.Run("arrays", func(t *testing.T) {
		testContains(t, [3]int{1, 2, 3}, 2, true)
		testContains(t, &[3]int{1, 2, 3}, 2, true)
		testContains(t, &[3]int{1, 2, 3}, 4, false)
	})
	t.Run("map values", func(t *testing.T) {
		testContains(t, map[string]bool{"a": true, "b": false}, true, true)
		testContains(t, map[string]bool{"a": true, "b": true}, false, false)
	})
	t.Run("interfaces", func(t *testing.T) {
		testContains[[]any, any](t, []any{1, nil}, nil, true)
		testContains[[]any, any](t, []any{1, 2}, nil, false)
		testContains(t, []any{1, "two", 3}, 3, true)
		testContains(t, []any{1, "two", 3}, 4, false)
		testContains(t, []any{1, "two", 3}, "two", true)
		testContains(t, []error{testSliceErr{"a"}}, testSliceErr{"a"}, true)
	})
	t.Run("pointers", func(t *testing.T) {
		p := ptr(1)

		testContains(t, []*int{p}, p, true)
		testContains(t, []*int{p}, ptr(1), true)
		testContains(t, []*int{p}, ptr(2), false)
		testContains[[]*int, *int](t, []*int{p}, nil, false)
		testContains[[]*int, *int](t, []*int{p, nil}, nil, true)
	})
	t.Run("element type", func(t *testing.T) {
		testContainsInvalid(t, []testType{"a"}, "a")
		testContainsInvalid(t, []string{"a"}, testType("a"))
		testContainsInvalid(t, []testSliceErr{{"a"}}, []string{"a"})
		testContainsInvalid(t, []<-chan int{bufferedChan(0)}, bufferedChan(0))
		testContainsInvalid(t, testType("Hello"), "e")
		testContainsInvalid(t, "Hello", testType("e"))
		testContainsInvalid[string, any](t, "Hello", nil)
		testContainsInvalid(t, "Hello", 2)
		testContainsInvalid(t, "<int Value>", 2)
		testContainsInvalid(t, "true", true)
		testContainsInvalid(t, map[string]bool{"a": true, "b": false}, "a")
		testContainsInvalid(t, []int{1}, "x")
		testContainsInvalid[[]int, any](t, []int{1}, nil)
	})
	t.Run("invalid", func(t *testing.T) {
		testContainsInvalid[any, int](t, nil, 5)
		testContainsInvalid(t, 5, 5)
		testContainsInvalid(t, bufferedChan(1), 1)
		testContainsInvalid(t, (*[3]int)(nil), 1)
		testContainsInvalid(t, ptr(1), 1)
	})
}

func TestEqualUnordered(t *testing.T) {
	t.Run("slices", func(t *testing.T) {
		testEqualUnordered(t, []int{1, 2, 3}, []int{3, 1, 2}, true)
		testEqualUnordered(t, []int{1, 2, 3}, []int{1, 2, 3}, true)
		testEqualUnordered(t, []int{1, 2}, []int{1, 2, 3}, false)
		testEqualUnordered(t, []int{1, 2, 3}, []int{1, 2}, false)
	})
	t.Run("duplicates", func(t *testing.T) {
		testEqualUnordered(t, []int{1, 2, 2}, []int{2, 1, 2}, true)
		testEqualUnordered(t, []int{1, 2, 2}, []int{1, 1, 2}, false)
		testEqualUnordered(t, [2]int{1, 1}, [2]int{1, 2}, false)
	})
	t.Run("nil and empty", func(t *testing.T) {
		testEqualUnordered(t, []int(nil), []int{}, true)
		testEqualUnordered(t, []int(nil), []int(nil), true)
	})
	t.Run("arrays", func(t *testing.T) {
		testEqualUnordered(t, [3]int{1, 2, 3}, [3]int{2, 3, 1}, true)
		testEqualUnordered(t, &[3]int{1, 2, 3}, &[3]int{2, 3, 1}, true)
		testEqualUnordered(t, &[3]int{1, 2, 3}, &[3]int{2, 3, 2}, false)
	})
	t.Run("element types", func(t *testing.T) {
		testEqualUnordered(t, testSliceErr{"a", "b"}, testSliceErr{"b", "a"}, true)
		testEqualUnordered(t, []*int{ptr(1), ptr(2)}, []*int{ptr(2), ptr(1)}, true)
		testEqualUnordered(t, []any{1, "a", nil}, []any{nil, 1, "a"}, true)
		testEqualUnordered(t, []testStruct{{1, "a"}, {2, "b"}}, []testStruct{{2, "b"}, {1, "a"}}, true)
	})
	t.Run("invalid", func(t *testing.T) {
		testEqualUnordered(t, "ab", "ba", false)
		testEqualUnordered(t, 1, 1, false)
		testEqualUnordered(t, map[int]int{1: 1}, map[int]int{1: 1}, false)
		testEqualUnordered[any](t, nil, []int{}, false)
		testEqualUnordered[any](t, []int{1}, []int64{1}, false)
		testEqualUnordered[any](t, []int{1}, [1]int{1}, false)
		testEqualUnordered(t, (*[1]int)(nil), (*[1]int)(nil), false)
	})
}

func TestHasPrefix(t *testing.T) {
	t.Run("strings", func(t *testing.T) {
		testAffix(t, HasPrefix, "HasPrefix", "Hello World", "Hello", true)
		testAffix(t, HasPrefix, "HasPrefix", "Hello World", "World", false)
		testAffix(t, HasPrefix, "HasPrefix", "Hello", "Hello World", false)
		testAffix(t, HasPrefix, "HasPrefix", "Hello", "", true)
		testAffix(t, HasPrefix, "HasPrefix", "", "", true)
		testAffix[testType](t, HasPrefix, "HasPrefix", "Hello", "He", true)
	})
	t.Run("slices", func(t *testing.T) {
		testAffix(t, HasPrefix, "HasPrefix", []int{1, 2, 3}, []int{1, 2}, true)
		testAffix(t, HasPrefix, "HasPrefix", []int{1, 2, 3}, []int{2, 3}, false)
		testAffix(t, HasPrefix, "HasPrefix", []int{1, 2, 3}, []int{1, 2, 3}, true)
		testAffix(t, HasPrefix, "HasPrefix", []int{1, 2}, []int{1, 2, 3}, false)
		testAffix(t, HasPrefix, "HasPrefix", []int{1}, nil, true)
		testAffix(t, HasPrefix, "HasPrefix", []int(nil), []int{}, true)
		testAffix(t, HasPrefix, "HasPrefix", []*int{ptr(1), ptr(2)}, []*int{ptr(1)}, true)
		testAffix(t, HasPrefix, "HasPrefix", testSliceErr{"a", "b"}, testSliceErr{"a"}, true)
	})
	t.Run("invalid", func(t *testing.T) {
		testAffix(t, HasPrefix, "HasPrefix", 5, 5, false)
		testAffix(t, HasPrefix, "HasPrefix", [2]int{1, 2}, [2]int{1, 2}, false)
		testAffix(t, HasPrefix, "HasPrefix", map[int]int{}, map[int]int{}, false)
		testAffix[any](t, HasPrefix, "HasPrefix", nil, "a", false)
		testAffix[any](t, HasPrefix, "HasPrefix", "a", nil, false)
		testAffix[any](t, HasPrefix, "HasPrefix", "a", testType("a"), false)
		testAffix[any](t, HasPrefix, "HasPrefix", []int{1}, []int64{1}, false)
	})
}

func TestHasSuffix(t *testing.T) {
	t.Run("strings", func(t *testing.T) {
		testAffix(t, HasSuffix, "HasSuffix", "Hello World", "World", true)
		testAffix(t, HasSuffix, "HasSuffix", "Hello World", "Hello", false)
		testAffix(t, HasSuffix, "HasSuffix", "World", "Hello World", false)
		testAffix(t, HasSuffix, "HasSuffix", "Hello", "", true)
		testAffix(t, HasSuffix, "HasSuffix", "", "", true)
		testAffix[testType](t, HasSuffix, "HasSuffix", "Hello", "lo", true)
	})
	t.Run("slices", func(t *testing.T) {
		testAffix(t, HasSuffix, "HasSuffix", []int{1, 2, 3}, []int{2, 3}, true)
		testAffix(t, HasSuffix, "HasSuffix", []int{1, 2, 3}, []int{1, 2}, false)
		testAffix(t, HasSuffix, "HasSuffix", []int{1, 2, 3}, []int{1, 2, 3}, true)
		testAffix(t, HasSuffix, "HasSuffix", []int{2, 3}, []int{1, 2, 3}, false)
		testAffix(t, HasSuffix, "HasSuffix", []int{1}, nil, true)
		testAffix(t, HasSuffix, "HasSuffix", []int(nil), []int{}, true)
		testAffix(t, HasSuffix, "HasSuffix", []*int{ptr(1), ptr(2)}, []*int{ptr(2)}, true)
		testAffix(t, HasSuffix, "HasSuffix", testSliceErr{"a", "b"}, testSliceErr{"b"}, true)
	})
	t.Run("invalid", func(t *testing.T) {
		testAffix(t, HasSuffix, "HasSuffix", 5, 5, false)
		testAffix(t, HasSuffix, "HasSuffix", [2]int{1, 2}, [2]int{1, 2}, false)
		testAffix(t, HasSuffix, "HasSuffix", map[int]int{}, map[int]int{}, false)
		testAffix[any](t, HasSuffix, "HasSuffix", nil, "a", false)
		testAffix[any](t, HasSuffix, "HasSuffix", "a", nil, false)
		testAffix[any](t, HasSuffix, "HasSuffix", "a", testType("a"), false)
		testAffix[any](t, HasSuffix, "HasSuffix", []int{1}, []int64{1}, false)
	})
}

func TestError(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		testError(t, nil, false)
	})
	t.Run("non-nil", func(t *testing.T) {
		testError(t, errors.New("ooh"), true)
		testError(t, testErr{}, true)
		testError(t, testSliceErr{"a"}, true)
	})
	t.Run("typed nil", func(t *testing.T) {
		var err *testErr

		testError(t, err, true)
		testError(t, testSliceErr(nil), true)
	})
}

func TestErrorIs(t *testing.T) {
	err := errors.New("ooh")

	t.Run("nil", func(t *testing.T) {
		testErrorIs(t, nil, nil, true)
		testErrorIs(t, errors.New("ooh"), nil, false)
	})
	t.Run("direct", func(t *testing.T) {
		testErrorIs(t, err, err, true)
	})
	t.Run("wrapped", func(t *testing.T) {
		testErrorIs(t, errors.Join(errors.New("ooh1"), err), err, true)
	})
}

func TestErrorAs(t *testing.T) {
	var target *testPtrErr
	var iface interface{ Error() string }

	t.Run("assignable", func(t *testing.T) {
		testErrorAs(t, &testPtrErr{"a"}, &target, true)
		testErrorAs(t, fmt.Errorf("wrapped: %w", &testPtrErr{"a"}), &target, true)
		testErrorAs(t, errors.New("plain"), &iface, true)
	})
	t.Run("not assignable", func(t *testing.T) {
		testErrorAs(t, errors.New("plain"), &target, false)
		testErrorAs(t, nil, &target, false)
	})
	t.Run("invalid target", func(t *testing.T) {
		testErrorAs(t, errors.New("plain"), nil, false)
		testErrorAs(t, errors.New("plain"), target, false)
		testErrorAs(t, errors.New("plain"), (*error)(nil), false)
		testErrorAs(t, errors.New("plain"), ptr(1), false)
	})
}

func TestErrorContains(t *testing.T) {
	t.Run("contains", func(t *testing.T) {
		testErrorContains(t, errors.New("file not found"), "not found", true)
		testErrorContains(t, errors.New("file not found"), "", true)
		testErrorContains(t, fmt.Errorf("open: %w", errors.New("not found")), "open: not", true)
		testErrorContains(t, testSliceErr(nil), "Slice", true)
		testErrorContains(t, (*testPtrErr)(nil), "<nil>", true)
	})
	t.Run("not contains", func(t *testing.T) {
		testErrorContains(t, errors.New("file not found"), "denied", false)
	})
	t.Run("nil", func(t *testing.T) {
		testErrorContains(t, nil, "", false)
	})
}

func TestMatches(t *testing.T) {
	t.Run("matching", func(t *testing.T) {
		testMatches(t, "Hello World", `^Hello`, true)
		testMatches(t, "Hello World", `World$`, true)
		testMatches(t, "abc123", `\d+`, true)
	})
	t.Run("not matching", func(t *testing.T) {
		testMatches(t, "Hello World", `\d+`, false)
	})
	t.Run("invalid pattern", func(t *testing.T) {
		testMatches(t, "Hello World", `[`, false)

		tt := newLogger()
		if NotMatches(tt, "Hello World", `[`) {
			t.Errorf("NotMatches with invalid pattern should return false: %s", tt.LastError)
		}
	})
}

func TestEqualJSON(t *testing.T) {
	t.Run("values", func(t *testing.T) {
		testEqualJSON(t, "\"Hello World\"", "\"Hello World\"", true)
		testEqualJSON(t, "\"Hello World\"", "\"Hello World!\"", false)
		testEqualJSON(t, "false", "false", true)
	})
	t.Run("structures", func(t *testing.T) {
		testEqualJSON(t, `{"x":10, "y":16}`, `{"x":10,"y":16.000}`, true)
		testEqualJSON(t, `[1, [2, {"a": 3.0}]]`, `[1, [2, {"a": 3}]]`, true)
	})
	t.Run("numbers", func(t *testing.T) {
		testEqualJSON(t, "123", "123", true)
		testEqualJSON(t, "123.0", "123", true)
		testEqualJSON(t, "123.3", "123", false)
		testEqualJSON(t, `[1e2, 0.5]`, `[100, 5e-1]`, true)
		testEqualJSON(t, `1E+2`, `100`, true)
		testEqualJSON(t, `1.50`, `15e-1`, true)
		testEqualJSON(t, `0.00`, `-0e5`, true)
		testEqualJSON(t, `-1`, `1`, false)
		testEqualJSON(t, `0.001`, `1e-3`, true)
		testEqualJSON(t, `0.001`, `1e-2`, false)
	})
	t.Run("float64 numbers", func(t *testing.T) {
		testEqualJSON(t, `{"id":9007199254740993}`, `{"id":9007199254740992}`, true)
		testEqualJSON(t, `{"id":9007199254740994}`, `{"id":9007199254740992}`, false)
		testEqualJSON(t, `1.0000000000000001`, `1`, true)
		testEqualJSON(t, `1e308`, `10e307`, true)
		testEqualJSON(t, `1e9999999`, `1e9999999`, false)
	})
	t.Run("invalid", func(t *testing.T) {
		testEqualJSON(t, "Hello World", "Hello World", false)
		testEqualJSON(t, `1 2`, `1`, false)
		testEqualJSON(t, `1`, `1 }`, false)
		testEqualJSON(t, "1\f", `1`, false)
		testEqualJSON(t, "1\u00a0", `1`, false)
		testEqualJSON(t, `{1:2}`, `{1:2}`, false)
		testEqualJSON(t, `{"a" 1}`, `{"a" 1}`, false)
		testEqualJSON(t, `{"a":1 "b":2}`, `{"a":1 "b":2}`, false)
		testEqualJSON(t, `{"a":1,}`, `{"a":1,}`, false)
		testEqualJSON(t, `[1 2]`, `[1 2]`, false)
		testEqualJSON(t, `[1,]`, `[1,]`, false)
		testEqualJSON(t, `[1`, `[1`, false)
		testEqualJSON(t, ``, ``, false)
	})
	t.Run("duplicate keys", func(t *testing.T) {
		testEqualJSON(t, `{"a":1,"a":2}`, `{"a":2}`, true)
		testEqualJSON(t, `{"a":1,"a":2}`, `{"a":1}`, false)
		testEqualJSON(t, `[{"a":1}, {"a":1}]`, `[{"a":1}, {"a":1}]`, true)
		testEqualJSON(t, `{"a":{"b":1,"b":1}}`, `{"a":{"b":1}}`, true)
	})
	t.Run("empty", func(t *testing.T) {
		testEqualJSON(t, `{}`, ` { } `, true)
		testEqualJSON(t, `[]`, `[ ]`, true)
		testEqualJSON(t, `[]`, `{}`, false)
		testEqualJSON(t, `null`, `null`, true)
	})
	t.Run("whitespace", func(t *testing.T) {
		testEqualJSON(t, " \t\r\n1 \t\r\n", `1`, true)
	})
}

func TestJSON(t *testing.T) {
	t.Run("maps", func(t *testing.T) {
		testJSON(t, map[string]any{"a": 1, "b": true, "c": "Hello"}, `{"a":1,"b":true,"c":"Hello"}`, true)
	})
	t.Run("structs", func(t *testing.T) {
		testJSON(t, struct {
			A int `json:"a"`
			B string
		}{
			A: 1,
			B: "Hello",
		}, `{"a":1,"B":"Hello"}`, true)
	})
	t.Run("invalid", func(t *testing.T) {
		testJSON(t, "Hello", "", false)
	})
}

func TestPanics(t *testing.T) {
	testPanics(t, func() { panic("boom") }, true)
	testPanics(t, func() {}, false)
	testPanics(t, func() { panic(nil) }, true)
	testPanics(t, nil, false)
}

func TestPanicsWith(t *testing.T) {
	err := errors.New("oops")

	t.Run("no panic", func(t *testing.T) {
		testPanicsWith(t, func() {}, "boom", false)
	})
	t.Run("values", func(t *testing.T) {
		testPanicsWith(t, func() { panic("boom") }, "boom", true)
		testPanicsWith(t, func() { panic("boom") }, "other", false)
		testPanicsWith(t, func() { panic("boom") }, testType("boom"), false)
	})
	t.Run("errors", func(t *testing.T) {
		testPanicsWith(t, func() { panic(err) }, err, true)
		testPanicsWith(t, func() { panic(fmt.Errorf("wrapped: %w", err)) }, err, true)
		testPanicsWith(t, func() { panic(errors.New("other")) }, err, false)
		testPanicsWith(t, func() { panic("not-an-error") }, err, false)
		testPanicsWith(t, func() { panic(testSliceErr{"a"}) }, testSliceErr{"a"}, true)
		testPanicsWith(t, func() { panic(testSliceErr{"a"}) }, testSliceErr{"b"}, false)
		testPanicsWith(t, func() { panic(errors.New("boom")) }, "boom", true)
		testPanicsWith(t, func() { panic(errors.New("boom")) }, "bang", false)
		testPanicsWith(t, func() { panic(testSliceErr{"a"}) }, testSliceErr{"a"}.Error(), true)
	})
	t.Run("nil", func(t *testing.T) {
		testPanicsWith(t, func() { panic(nil) }, nil, true)
		testPanicsWith(t, func() { panic("boom") }, nil, false)
		testPanicsWith(t, nil, nil, false)
	})
}

func TestNotPanics(t *testing.T) {
	testNotPanics(t, func() { panic("boom") }, false)
	testNotPanics(t, func() {}, true)
	testNotPanics(t, nil, false)
}

func TestAllocates(t *testing.T) {
	t.Run("agrees with a hundred runs", func(t *testing.T) {
		for _, expected := range []int{0, 1} {
			tt, other := newLogger(), newLogger()
			held := Allocates(tt, allocateOnce, expected)
			runs := AllocatesRuns(other, allocateOnce, expected, 100)
			if held != runs || tt.LastError != other.LastError {
				t.Errorf("Allocates(%d) should agree with AllocatesRuns(%d, 100): %s, %s", expected, expected, tt.LastError, other.LastError)
			}
		}
	})
}

func TestAllocatesRuns(t *testing.T) {
	t.Run("passes for the allocations of the function", func(t *testing.T) {
		testAllocatesRuns(t, func() {}, 0, 100, true)
		testAllocatesRuns(t, allocateOnce, 1, 1, true)
		testAllocatesRuns(t, allocateOnce, 1, 100, true)
	})
	t.Run("fails for other allocations, except under the race detector", func(t *testing.T) {
		testAllocatesRuns(t, allocateOnce, 0, 100, race)
	})
	t.Run("fails for runs below one", func(t *testing.T) {
		testAllocatesRuns(t, allocateOnce, 0, 0, false)
		testAllocatesRuns(t, allocateOnce, 0, -1, false)
	})
	t.Run("fails for a nil function", func(t *testing.T) {
		testAllocatesRuns(t, nil, 0, 100, false)
	})
	t.Run("fails in a parallel test", func(t *testing.T) {
		t.Parallel()

		testAllocatesRuns(t, func() {}, 0, 100, false)
	})
}

func TestMessagesWithAddresses(t *testing.T) {
	x := 1
	p := &x
	s := []int{1, 2}
	c := make(chan int)

	var cycle selfPointer
	cycle = &cycle

	testMessages(t, []messageCase{
		{"Same", func(t Testing) bool { return Same(t, s, s[:1]) }, fmt.Sprintf("Should be same\n  actual: [%p] []int{1, 2}\nexpected: [%p] []int{1}", s, s)},
		{"NotSame", func(t Testing) bool { return NotSame(t, &x, &x) }, fmt.Sprintf("Should not be same\n  actual: [%p] (*int)(%p)", &x, &x)},
		{"Equal function", func(t Testing) bool { return Equal(t, ptr, ptr) }, fmt.Sprintf("Should be equal\n  actual: (func(int) *int)(%p)\nexpected: (func(int) *int)(%p)\n    hint: values print the same but are not deeply equal", ptr, ptr)},
		{"JSON", func(t Testing) bool { return JSON(t, c, "1") }, fmt.Sprintf("Should be marshalable\n  actual: (chan int)(%p)", c)},
		{"nested pointer", func(t Testing) bool { return Equal(t, &p, nil) }, fmt.Sprintf("Should be equal\n  actual: &(*int)(%p)\nexpected: (**int)(nil)", p)},
		{"pointer cycle", func(t Testing) bool { return Nil(t, cycle) }, fmt.Sprintf("Should be nil\n  actual: &(assert_test.selfPointer)(%p)", cycle)},
	})
}

func TestMessages(t *testing.T) {
	testMessages(t, []messageCase{
		{"bytes", func(t Testing) bool { return Contains(t, []byte("abc"), 'a') }, "Should have element of same type\n  actual: []byte{0x61, 0x62, 0x63}\n element: int32(97)"},
		{"Contains nil array pointer", func(t Testing) bool { return Contains(t, (*[3]int)(nil), 1) }, "Should be non-nil array pointer\n  actual: (*[3]int)(nil)\n element: 1"},
		{"EqualUnordered nil array pointer", func(t Testing) bool { return EqualUnordered(t, &[1]int{1}, nil) }, "Should be non-nil array pointer\n  actual: &[1]int{1}\nexpected: (*[1]int)(nil)"},
	})
}

func Example_messages() {
	Equal(t, "Ann", "Bob", "user.Name: ")

	// Output:
	// user.Name: Should be equal
	//   actual: "Ann"
	// expected: "Bob"
}

func ExampleFail() {
	Fail(t, "custom failure")

	// Output:
	// custom failure
}

func ExampleFailf() {
	Failf(t, "x=%d", 1)

	// Output:
	// x=1
}

func ExampleTrue() {
	True(t, 1 > 2)

	// Output:
	// Should be true
}

func ExampleFalse() {
	False(t, 2 > 1)

	// Output:
	// Should be false
}

func ExampleNil() {
	x := 1
	Nil(t, &x)

	// Output:
	// Should be nil
	//   actual: &1
}

func ExampleNotNil() {
	NotNil(t, (*int)(nil))

	// Output:
	// Should not be nil
	//   actual: (*int)(nil)
}

func ExampleZero() {
	Zero(t, 5*time.Second)

	// Output:
	// Should be zero
	//   actual: 5s
}

func ExampleNotZero() {
	NotZero(t, "")

	// Output:
	// Should not be zero
	//   actual: ""
}

func ExampleSame() {
	Same[any](t, new(int), new(int64))
	Same(t, 1, 1)

	// Output:
	// Should have same type
	//   actual: *int(&0)
	// expected: *int64(&0)
	// Should be reference
	//   actual: int(1)
	// expected: int(1)
}

func ExampleNotSame() {
	NotSame(t, 1, 1)

	// Output:
	// Should be reference
	//   actual: int(1)
	// expected: int(1)
}

func ExampleEqual() {
	x := 1
	Equal(t, []string{"a", "b"}, []string{"a", "c"})
	Equal(t, (*int)(nil), &x)
	Equal[any](t, 1, int64(1))
	Equal(t, uint(5), uint(6))
	Equal(t, math.NaN(), math.NaN())

	// Output:
	// Should be equal
	//   actual: []string{"a", "b"}
	// expected: []string{"a", "c"}
	// Should be equal
	//   actual: (*int)(nil)
	// expected: &1
	// Should be equal
	//   actual: int(1)
	// expected: int64(1)
	// Should be equal
	//   actual: 5
	// expected: 6
	// Should be equal
	//   actual: NaN
	// expected: NaN
	//     hint: values print the same but are not deeply equal
}

func ExampleNotEqual() {
	NotEqual(t, 1, 1)

	// Output:
	// Should not be equal
	//   actual: 1
}

func ExampleEqualDelta() {
	EqualDelta(t, 1, 3, 1)
	EqualDelta(t, 1.5, 1.0, 0.25)
	EqualDelta(t, time.Second, 2*time.Second, 100*time.Millisecond)
	EqualDelta[int8](t, 127, -128, 1)
	EqualDelta(t, 1, 2, -1)

	// Output:
	// Should be equal in delta
	//   actual: 1
	// expected: 3
	//    delta: 1
	//     diff: 2
	// Should be equal in delta
	//   actual: 1.5
	// expected: 1
	//    delta: 0.25
	//     diff: 0.5
	// Should be equal in delta
	//   actual: 1s
	// expected: 2s
	//    delta: 100ms
	//     diff: 1s
	// Should be equal in delta
	//   actual: 127
	// expected: -128
	//    delta: 1
	//     diff: 255
	// Should have non-negative delta
	//   actual: 1
	// expected: 2
	//    delta: -1
}

func ExampleNotEqualDelta() {
	NotEqualDelta(t, 1, 2, 1)

	// Output:
	// Should not be equal in delta
	//   actual: 1
	// expected: 2
	//    delta: 1
	//     diff: 1
}

func ExampleGreater() {
	Greater(t, 1, 2)
	Greater(t, time.Second, time.Minute)
	Greater(t, math.NaN(), 1)

	// Output:
	// Should be greater
	//   actual: 1
	//    bound: 2
	// Should be greater
	//   actual: 1s
	//    bound: 1m0s
	// Should not be NaN
	//   actual: NaN
	//    bound: 1
}

func ExampleGreaterOrEqual() {
	GreaterOrEqual(t, 1, 2)

	// Output:
	// Should be greater or equal
	//   actual: 1
	//    bound: 2
}

func ExampleLess() {
	Less(t, "b", "a")

	// Output:
	// Should be less
	//   actual: "b"
	//    bound: "a"
}

func ExampleLessOrEqual() {
	LessOrEqual(t, 2, 1)

	// Output:
	// Should be less or equal
	//   actual: 2
	//    bound: 1
}

func ExampleLength() {
	Length(t, []string{"a"}, 2)
	Length(t, 5, 2)

	// Output:
	// Should have length
	//   actual: []string{"a"}
	//   length: 1
	// expected: 2
	// Should be iterable
	//   actual: 5
}

func ExampleEmpty() {
	Empty(t, []int{1})

	// Output:
	// Should be empty
	//   actual: []int{1}
}

func ExampleNotEmpty() {
	NotEmpty(t, "")

	// Output:
	// Should not be empty
	//   actual: ""
}

func ExampleContains() {
	Contains(t, []int{1, 2}, 3)
	Contains(t, "abc", "x")
	Contains(t, []int64{1, 2}, 1)
	Contains(t, json.Number("12"), "1")
	Contains(t, 5, 2)

	// Output:
	// Should contain element
	//   actual: []int{1, 2}
	//  element: 3
	// Should contain element
	//   actual: "abc"
	//  element: "x"
	// Should have element of same type
	//   actual: []int64{1, 2}
	//  element: int(1)
	// Should have element of same type
	//   actual: json.Number("12")
	//  element: string("1")
	// Should be iterable
	//   actual: 5
	//  element: 2
}

func ExampleNotContains() {
	NotContains(t, map[string]int{"a": 1}, 1)

	// Output:
	// Should not contain element
	//   actual: map[string]int{"a":1}
	//  element: 1
}

func ExampleEqualUnordered() {
	EqualUnordered(t, []int{1, 2, 2}, []int{2, 1, 3})
	EqualUnordered(t, [1]time.Duration{time.Second}, [1]time.Duration{time.Minute})
	EqualUnordered[any](t, []int{}, []uint{})
	EqualUnordered(t, "a", "a")

	// Output:
	// Should be equal in any order
	//   actual: []int{1, 2, 2}
	// expected: []int{2, 1, 3}
	//    extra: []int{2}
	//  missing: []int{3}
	// Should be equal in any order
	//   actual: [1]time.Duration{1000000000}
	// expected: [1]time.Duration{60000000000}
	//    extra: []time.Duration{1000000000}
	//  missing: []time.Duration{60000000000}
	// Should have same type
	//   actual: []int{}
	// expected: []uint{}
	// Should be array or slice
	//   actual: "a"
	// expected: "a"
}

func ExampleHasPrefix() {
	HasPrefix(t, "/api/users", "/v1/")
	HasPrefix[any](t, "1", json.Number("1"))
	HasPrefix(t, 1, 1)

	// Output:
	// Should have prefix
	//   actual: "/api/users"
	//   prefix: "/v1/"
	// Should have same type
	//   actual: string("1")
	//   prefix: json.Number("1")
	// Should be string or slice
	//   actual: 1
	//   prefix: 1
}

func ExampleHasSuffix() {
	HasSuffix(t, []string{"a", "b"}, []string{"a"})

	// Output:
	// Should have suffix
	//   actual: []string{"a", "b"}
	//   suffix: []string{"a"}
}

func ExampleError() {
	Error(t, nil)

	// Output:
	// Should be error
}

func ExampleNoError() {
	var pathErr *fs.PathError
	NoError(t, errors.New("boom"))
	NoError(t, errors.New("line 1\nline 2"))
	NoError(t, pathErr)

	// Output:
	// Should not be error
	//      msg: boom
	//    error: *errors.errorString
	// Should not be error
	//      msg: line 1
	//           line 2
	//    error: *errors.errorString
	// Should not be error
	//      msg: <nil>
	//    error: *fs.PathError
}

func ExampleErrorIs() {
	ErrorIs(t, errors.New("boom"), io.EOF)

	// Output:
	// Should match error
	//      msg: boom
	//    error: *errors.errorString
	//   target: &errors.errorString{s:"EOF"}
}

func ExampleNotErrorIs() {
	NotErrorIs(t, io.EOF, io.EOF)

	// Output:
	// Should not match error
	//      msg: EOF
	//    error: *errors.errorString
	//   target: &errors.errorString{s:"EOF"}
}

func ExampleErrorAs() {
	var pathErr *fs.PathError
	ErrorAs(t, errors.New("boom"), &pathErr)
	ErrorAs(t, errors.New("boom"), pathErr)

	// Output:
	// Should be assignable to target
	//      msg: boom
	//    error: *errors.errorString
	//   target: **fs.PathError
	// Should have pointer to error or interface target
	//   target: *fs.PathError
}

func ExampleErrorContains() {
	ErrorContains(t, errors.New("boom"), "bang")
	ErrorContains(t, nil, "bang")

	// Output:
	// Should contain substring
	//      msg: boom
	//    error: *errors.errorString
	//   substr: "bang"
	// Should be error
	//   substr: "bang"
}

func ExampleMatches() {
	Matches(t, "abc", `^\d+$`)
	Matches(t, "abc", `[`)

	// Output:
	// Should match regexp
	//   actual: "abc"
	//  pattern: ^\d+$
	// Should be valid regexp
	//  pattern: [
	//      err: error parsing regexp: missing closing ]: `[`
}

func ExampleNotMatches() {
	NotMatches(t, "123", `^\d+$`)

	// Output:
	// Should not match regexp
	//   actual: "123"
	//  pattern: ^\d+$
}

func ExampleEqualJSON() {
	EqualJSON(t, `{"id":1}`, `{"id":2}`)
	EqualJSON(t, "[\n  1\n]", `[2]`)
	EqualJSON(t, `1 x`, `1`)
	EqualJSON(t, `1`, `x`)

	// Output:
	// Should be equal JSON
	//   actual: {"id":1}
	// expected: {"id":2}
	// Should be equal JSON
	//   actual: [
	//             1
	//           ]
	// expected: [2]
	// Should be valid JSON
	//   actual: 1 x
	//      err: invalid character 'x' after top-level value
	// Should be valid JSON
	// expected: x
	//      err: invalid character 'x' looking for beginning of value
}

func ExampleJSON() {
	JSON(t, map[string]int{"id": 1}, `{"id":2}`)

	// Output:
	// Should be equal JSON
	//   actual: {"id":1}
	// expected: {"id":2}
}

func ExamplePanics() {
	Panics(t, func() {
	})
	Panics(t, nil)

	// Output:
	// Should panic
	// Should be non-nil function
}

func ExamplePanicsWith() {
	PanicsWith(t, func() {
		panic("boom")
	}, "bang")
	PanicsWith(t, func() {
	}, "bang")
	PanicsWith(t, func() {
		panic(1)
	}, int64(1))
	PanicsWith(t, func() {
		panic(io.EOF)
	}, io.ErrUnexpectedEOF)
	PanicsWith(t, func() {
		panic(io.EOF)
	}, "unexpected EOF")
	PanicsWith(t, func() {
		zero := 0
		_ = 1 / zero
	}, "integer divide by zero")

	// Output:
	// Should panic with value
	//   actual: "boom"
	// expected: "bang"
	// Should panic
	// expected: "bang"
	// Should panic with value
	//   actual: int(1)
	// expected: int64(1)
	// Should panic with value
	//      msg: EOF
	//   actual: &errors.errorString{s:"EOF"}
	// expected: &errors.errorString{s:"unexpected EOF"}
	// Should panic with value
	//      msg: EOF
	//   actual: &errors.errorString{s:"EOF"}
	// expected: "unexpected EOF"
	// Should panic with value
	//      msg: runtime error: integer divide by zero
	//   actual: runtime.errorString("integer divide by zero")
	// expected: string("integer divide by zero")
}

func ExampleNotPanics() {
	NotPanics(t, func() {
		panic("boom")
	})
	NotPanics(t, func() {
		panic(nil)
	})
	NotPanics(t, func() {
		zero := 0
		_ = 1 / zero
	})

	// Output:
	// Should not panic
	//    value: "boom"
	// Should not panic
	//    value: <nil>
	// Should not panic
	//      msg: runtime error: integer divide by zero
	//    value: "integer divide by zero"
}

func ExampleAllocates() {
	Allocates(t, func() {}, 0)
	Allocates(t, nil, 0)

	// Output:
	// Should be non-nil function
}

func testAssert(t *testing.T, condition bool, result bool) {
	t.Helper()

	tt := newLogger()
	if True(tt, condition) != result {
		t.Errorf("True(%#v) should return %#v: %s", condition, result, tt.LastError)
	}

	tt = newLogger()
	if False(tt, condition) != !result {
		t.Errorf("False(%#v) should return %#v: %s", condition, !result, tt.LastError)
	}
}

func testEqual[T Comparable](t *testing.T, actual, expected T, result bool) {
	t.Helper()

	tt := newLogger()
	if Equal(tt, actual, expected) != result {
		t.Errorf("Equal(%#v,%#v) should return %#v: %s", actual, expected, result, tt.LastError)
	}

	tt = newLogger()
	if NotEqual(tt, actual, expected) != !result {
		t.Errorf("NotEqual(%#v,%#v) should return %#v: %s", actual, expected, !result, tt.LastError)
	}
}

func testEqualDelta[T Numeric](t *testing.T, actual, expected, delta T, result bool) {
	t.Helper()

	tt := newLogger()
	if EqualDelta(tt, actual, expected, delta) != result {
		t.Errorf("EqualDelta(%#v,%#v,%#v) should return %#v: %s", actual, expected, delta, result, tt.LastError)
	}

	tt = newLogger()
	if NotEqualDelta(tt, actual, expected, delta) != !result {
		t.Errorf("NotEqualDelta(%#v,%#v,%#v) should return %#v: %s", actual, expected, delta, !result, tt.LastError)
	}
}

func testEqualDeltaInvalid[T Numeric](t *testing.T, actual, expected, delta T) {
	t.Helper()

	tt := newLogger()
	if EqualDelta(tt, actual, expected, delta) {
		t.Errorf("EqualDelta(%v,%v,%v) should return false", actual, expected, delta)
	}

	tt = newLogger()
	if NotEqualDelta(tt, actual, expected, delta) {
		t.Errorf("NotEqualDelta(%v,%v,%v) should return false", actual, expected, delta)
	}
}

func testNil(t *testing.T, actual any, result bool) {
	t.Helper()

	tt := newLogger()
	if Nil(tt, actual) != result {
		t.Errorf("Nil(%#v) should return %#v: %s", actual, result, tt.LastError)
	}

	tt = newLogger()
	if NotNil(tt, actual) != !result {
		t.Errorf("NotNil(%#v) should return %#v: %s", actual, !result, tt.LastError)
	}
}

func testZero(t *testing.T, actual any, result bool) {
	t.Helper()

	tt := newLogger()
	if Zero(tt, actual) != result {
		t.Errorf("Zero(%#v) should return %#v: %s", actual, result, tt.LastError)
	}

	tt = newLogger()
	if NotZero(tt, actual) != !result {
		t.Errorf("NotZero(%#v) should return %#v: %s", actual, !result, tt.LastError)
	}
}

func testSame[T Reference](t *testing.T, actual, expected T, result bool) {
	t.Helper()

	tt := newLogger()
	if Same(tt, actual, expected) != result {
		t.Errorf("Same(%#v,%#v) should return %#v: %s", actual, expected, result, tt.LastError)
	}

	tt = newLogger()
	if NotSame(tt, actual, expected) != !result {
		t.Errorf("NotSame(%#v,%#v) should return %#v: %s", actual, expected, !result, tt.LastError)
	}
}

func testSameInvalid[T Reference](t *testing.T, actual, expected T) {
	t.Helper()

	tt := newLogger()
	if Same(tt, actual, expected) {
		t.Errorf("Same(%#v,%#v) should return false: %s", actual, expected, tt.LastError)
	}

	tt = newLogger()
	if NotSame(tt, actual, expected) {
		t.Errorf("NotSame(%#v,%#v) should return false: %s", actual, expected, tt.LastError)
	}
}

func testOrder[T Ordered](t *testing.T, assertion func(Testing, T, T, ...string) bool, name string, actual, expected T, result bool) {
	t.Helper()

	tt := newLogger()
	if assertion(tt, actual, expected) != result {
		t.Errorf("%s(%#v,%#v) should return %#v: %s", name, actual, expected, result, tt.LastError)
	}
}

func testLength[T any](t *testing.T, actual T, expected int, result bool) {
	t.Helper()

	tt := newLogger()
	if Length(tt, actual, expected) != result {
		t.Errorf("Length(%#v,%#v) should return %#v: %s", actual, expected, result, tt.LastError)
	}
}

func testEmpty[T any](t *testing.T, actual T, result bool) {
	t.Helper()

	tt := newLogger()
	if Empty(tt, actual) != result {
		t.Errorf("Empty(%#v) should return %#v: %s", actual, result, tt.LastError)
	}

	tt = newLogger()
	if NotEmpty(tt, actual) != !result {
		t.Errorf("NotEmpty(%#v) should return %#v: %s", actual, !result, tt.LastError)
	}
}

func testContains[S Iterable, E Comparable](t *testing.T, actual S, element E, result bool) {
	t.Helper()

	tt := newLogger()
	if Contains(tt, actual, element) != result {
		t.Errorf("Contains(%#v,%#v) should return %#v: %s", actual, element, result, tt.LastError)
	}

	tt = newLogger()
	if NotContains(tt, actual, element) != !result {
		t.Errorf("NotContains(%#v,%#v) should return %#v: %s", actual, element, !result, tt.LastError)
	}
}

func testContainsInvalid[S Iterable, E Comparable](t *testing.T, actual S, element E) {
	t.Helper()

	tt := newLogger()
	if Contains(tt, actual, element) {
		t.Errorf("Contains(%#v,%#v) should return false: %s", actual, element, tt.LastError)
	}

	tt = newLogger()
	if NotContains(tt, actual, element) {
		t.Errorf("NotContains(%#v,%#v) should return false: %s", actual, element, tt.LastError)
	}
}

func testEqualUnordered[S Iterable](t *testing.T, actual, expected S, result bool) {
	t.Helper()

	tt := newLogger()
	if EqualUnordered(tt, actual, expected) != result {
		t.Errorf("EqualUnordered(%#v,%#v) should return %#v: %s", actual, expected, result, tt.LastError)
	}
}

func testAffix[S Iterable](t *testing.T, assertion func(Testing, S, S, ...string) bool, name string, actual, affix S, result bool) {
	t.Helper()

	tt := newLogger()
	if assertion(tt, actual, affix) != result {
		t.Errorf("%s(%#v,%#v) should return %#v: %s", name, actual, affix, result, tt.LastError)
	}
}

func testError(t *testing.T, err error, result bool) {
	t.Helper()

	tt := newLogger()
	if Error(tt, err) != result {
		t.Errorf("Error(%#v) should return %#v", err, result)
	}

	tt = newLogger()
	if NoError(tt, err) != !result {
		t.Errorf("NoError(%#v) should return %#v", err, !result)
	}
}

func testErrorIs(t *testing.T, err, target error, result bool) {
	t.Helper()

	tt := newLogger()
	if ErrorIs(tt, err, target) != result {
		t.Errorf("ErrorIs(%#v,%#v) should return %#v", err, target, result)
	}

	tt = newLogger()
	if NotErrorIs(tt, err, target) != !result {
		t.Errorf("NotErrorIs(%#v,%#v) should return %#v", err, target, !result)
	}
}

func testErrorAs(t *testing.T, err error, target any, result bool) {
	t.Helper()

	tt := newLogger()
	if ErrorAs(tt, err, target) != result {
		t.Errorf("ErrorAs(%#v,%T) should return %#v: %s", err, target, result, tt.LastError)
	}
}

func testErrorContains(t *testing.T, err error, substr string, result bool) {
	t.Helper()

	tt := newLogger()
	if ErrorContains(tt, err, substr) != result {
		t.Errorf("ErrorContains(%#v,%#v) should return %#v: %s", err, substr, result, tt.LastError)
	}
}

func testMatches(t *testing.T, actual, pattern string, result bool) {
	t.Helper()

	tt := newLogger()
	if Matches(tt, actual, pattern) != result {
		t.Errorf("Matches(%#v,%#v) should return %#v: %s", actual, pattern, result, tt.LastError)
	}

	// NotMatches inverts the result only for valid patterns
	if _, err := regexp.Compile(pattern); err == nil {
		tt = newLogger()
		if NotMatches(tt, actual, pattern) != !result {
			t.Errorf("NotMatches(%#v,%#v) should return %#v: %s", actual, pattern, !result, tt.LastError)
		}
	}
}

func testEqualJSON(t *testing.T, actual, expected string, result bool) {
	t.Helper()

	tt := newLogger()
	if EqualJSON(tt, actual, expected) != result {
		t.Errorf("EqualJSON(%#v,%#v) should return %#v: %s", actual, expected, result, tt.LastError)
	}
}

func testJSON(t *testing.T, actual any, expected string, result bool) {
	t.Helper()

	tt := newLogger()
	if JSON(tt, actual, expected) != result {
		t.Errorf("JSON(%#v,%#v) should return %#v: %s", actual, expected, result, tt.LastError)
	}
}

func testPanics(t *testing.T, fn func(), result bool) {
	t.Helper()

	tt := newLogger()
	if Panics(tt, fn) != result {
		t.Errorf("Panics() should return %#v: %s", result, tt.LastError)
	}
}

func testPanicsWith(t *testing.T, fn func(), expected any, result bool) {
	t.Helper()

	tt := newLogger()
	if PanicsWith(tt, fn, expected) != result {
		t.Errorf("PanicsWith(%#v) should return %#v: %s", expected, result, tt.LastError)
	}
}

func testNotPanics(t *testing.T, fn func(), result bool) {
	t.Helper()

	tt := newLogger()
	if NotPanics(tt, fn) != result {
		t.Errorf("NotPanics() should return %#v: %s", result, tt.LastError)
	}
}

func testAllocatesRuns(t *testing.T, fn func(), expected, runs int, result bool) {
	t.Helper()

	tt := newLogger()
	if AllocatesRuns(tt, fn, expected, runs) != result {
		t.Errorf("AllocatesRuns(%d, %d) should return %#v: %s", expected, runs, result, tt.LastError)
	}
}

func testMessages(t *testing.T, cases []messageCase) {
	t.Helper()

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tt := newLogger()
			if c.assert(tt) {
				t.Errorf("should return false")
			}

			if !strings.HasPrefix(tt.LastError, c.expected) {
				t.Errorf("message should start with %q, got %q", c.expected, tt.LastError)
			}
		})
	}
}

type logger struct {
	LastError string
}

func (m *logger) Helper() {
}

func (m *logger) Errorf(format string, args ...any) {
	m.LastError = fmt.Sprintf(format, args...)
}

func newLogger() *logger {
	return &logger{}
}

func bufferedChan(n int) chan int {
	c := make(chan int, n)
	for i := range n {
		c <- i
	}

	return c
}

func ptr(i int) *int {
	return &i
}

func allocateOnce() {
	sinkInts = make([]int, 8)
}

type messageCase struct {
	name     string
	assert   func(t Testing) bool
	expected string
}

type testFuncStruct struct {
	f func()
}

type testQuantity struct {
	value int
	unit  string
}

func (z testQuantity) IsZero() bool {
	return z.value == 0
}

type testErr struct{}

func (t testErr) Error() string {
	return "Custom error"
}

type selfPointer *selfPointer

type testType string

type testStruct struct {
	a int
	b string
}

type testPtrErr struct {
	msg string
}

func (t *testPtrErr) Error() string {
	return t.msg
}

type testSliceErr []string

func (t testSliceErr) Error() string {
	return "Slice error"
}

type stdout struct{}

func (stdout) Helper() {
}

func (stdout) Errorf(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
}

var (
	sinkInts []int

	t stdout
)

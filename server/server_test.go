package server

import (
	"testing"
	"time"
)

func TestBindStructSafetyAndTime(t *testing.T) {
	type InnerSrc struct {
		Tag string
	}
	type InnerDst struct {
		Tag string
	}
	type Src struct {
		Name    string
		Age     int
		Created time.Time
		Nested  InnerSrc
		Mismatch string
	}
	type Dst struct {
		Name    string
		Age     int
		Created time.Time
		Nested  InnerDst
		Mismatch int
	}

	if err := BindStruct(nil, &Dst{}); err == nil {
		t.Fatal("expected error for nil src")
	}
	var nilDst *Dst
	if err := BindStruct(Src{}, nilDst); err == nil {
		t.Fatal("expected error for typed nil dst")
	}

	now := time.Now().Truncate(time.Second)
	src := Src{
		Name:     "alice",
		Age:      30,
		Created:  now,
		Nested:   InnerSrc{Tag: "v1"},
		Mismatch: "should-skip",
	}
	var dst Dst
	if err := BindStruct(src, &dst); err != nil {
		t.Fatalf("BindStruct failed: %v", err)
	}
	if dst.Name != "alice" || dst.Age != 30 || !dst.Created.Equal(now) || dst.Nested.Tag != "v1" || dst.Mismatch != 0 {
		t.Fatalf("unexpected BindStruct result: %+v", dst)
	}
}

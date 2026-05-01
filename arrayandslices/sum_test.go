package main

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	data := []int{10, 11, 12}

	got := Sum(data)
	want := 33

	if got != want {
		t.Errorf("got %d want %d given, %v", got, want, data)
	}
}

func TestPalindromo(t *testing.T) {
	data := []string{
		"radar", "teste", "cabeça",
	}

	gots := []bool{}

	wants := []bool{true, false, false}

	for _, item := range data {
		gots = append(gots, IsPalindromo(item))
	}

	if !slices.Equal(gots, wants) {
		t.Errorf("got %v want %v", gots, wants)
	}
}

func TestSumSlices(t *testing.T) {
	data1 := []int{1, 1, 1}
	data2 := []int{1, 1}

	gotSum, gotTotal := SumSlices(data1, data2)
	wantSum := []int{3, 2}

	if !slices.Equal(wantSum, gotSum) {
		t.Errorf("got %d, want %d", gotSum[0], 3)
	}

	if gotTotal != 5 {
		t.Errorf("got %d, want %d", gotTotal, 5)
	}
}



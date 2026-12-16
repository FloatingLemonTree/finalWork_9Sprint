package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{-5, 0, 1, 10, 10_000}

	for _, size := range sizes {
		got := generateRandomElements(size)

		if size <= 0 {
			if got != nil {
				t.Errorf("generateRandomElements(%d) вернула слайс длины %d, ожидался nil", size, len(got))
			}
			continue
		}

		if len(got) != size {
			t.Errorf("Длина слайса равна %d, ожидалось %d", len(got), size)
			continue
		}

		for i, value := range got {
			if value < 1 || value > size {
				t.Errorf("got[%d] = %d, ожидалось число от 1 до %d", i, value, size)
				break
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	inputs := [][]int{
		nil,
		{},
		{42},
		{9, 5, 2},
		{3, 10, 7},
		{1, 2, 8},
		{2, 7, 3, 7},
		{4, 4, 4},
		{-15, -3, -21},
		{-5, 0, -2},
	}

	expected := []int{0, 0, 42, 9, 10, 8, 7, 4, -3, 0}

	for i, data := range inputs {
		got := maximum(data)

		if got != expected[i] {
			t.Errorf("maximum(%v) = %d, ожидалось %d", data, got, expected[i])
		}
	}
}

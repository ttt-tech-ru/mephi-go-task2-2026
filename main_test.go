package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	// нулевой размер
	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("для размера 0 ожидался пустой слайс, получили длину %d", len(data))
	}

	// отрицательный размер
	data = generateRandomElements(-5)
	if len(data) != 0 {
		t.Errorf("для размера -5 ожидался пустой слайс, получили длину %d", len(data))
	}

	data = generateRandomElements(1)
	if len(data) != 1 {
		t.Errorf("ожидалась длина 1, получили %d", len(data))
	}

	size := 1000
	data = generateRandomElements(size)
	if len(data) != size {
		t.Errorf("ожидалась длина %d, получили %d", size, len(data))
	}
	for i, value := range data {
		if value < 0 {
			t.Errorf("элемент %d отрицательный: %d", i, value)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"пустой слайс", []int{}, 0},
		{"nil слайс", nil, 0},
		{"один элемент", []int{7}, 7},
		{"максимум в начале", []int{50, 3, 12, 8}, 50},
		{"максимум в конце", []int{1, 2, 3, 99}, 99},
		{"максимум в середине", []int{4, 15, 100, 23, 9}, 100},
		{"одинаковые элементы", []int{5, 5, 5, 5}, 5},
		{"два элемента", []int{10, 20}, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	if got := maxChunks([]int{}); got != 0 {
		t.Errorf("для пустого слайса ожидался 0, получили %d", got)
	}

	// элементов меньше чем CHUNKS
	small := []int{3, 9, 1}
	if got := maxChunks(small); got != 9 {
		t.Errorf("maxChunks(%v) = %d, ожидалось 9", small, got)
	}

	// длина не делится на 8, максимум стоит в самом конце
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	if got := maxChunks(data); got != 11 {
		t.Errorf("maxChunks(%v) = %d, ожидалось 11", data, got)
	}

	// на случайных данных результат должен совпадать с обычным поиском
	random := generateRandomElements(10_003)
	want := maximum(random)
	if got := maxChunks(random); got != want {
		t.Errorf("maxChunks вернул %d, а maximum %d", got, want)
	}
}

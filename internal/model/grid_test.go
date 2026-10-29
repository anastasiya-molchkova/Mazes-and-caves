package model

import (
	"testing"
)

func TestNewGrid(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
		want [][]bool
	}{
		{
			name: "Стандартная сетка 3x4",
			rows: 3,
			cols: 4,
			want: [][]bool{
				{false, false, false, false},
				{false, false, false, false},
				{false, false, false, false},
			},
		},
		{
			name: "Минимальная сетка 1x1",
			rows: 1,
			cols: 1,
			want: [][]bool{{false}},
		},
		{
			name: "Нулевая сетка 0x0",
			rows: 0,
			cols: 0,
			want: [][]bool{},
		},
		{
			name: "Отрицательные строки",
			rows: -1,
			cols: 5,
			want: [][]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Обработка паники для отрицательных значений (make не принимает отрицательные числа)
			defer func() {
				if r := recover(); r != nil {
					if tt.rows < 0 || tt.cols < 0 {
						// Паника ожидаема для отрицательных размеров
						return
					}
					t.Errorf("Код запаниковал неожиданно: %v", r)
				}
			}()

			got := NewGrid(tt.rows, tt.cols)

			// Проверяем количество строк
			if len(got) != len(tt.want) {
				t.Fatalf("NewGrid(%d, %d) вернул %d строк, ожидалось %d", tt.rows, tt.cols, len(got), len(tt.want))
			}

			// Проверяем каждую строку и значения внутри
			for i := range got {
				if len(got[i]) != len(tt.want[i]) {
					t.Fatalf("В строке %d количество колонок %d, ожидалось %d", i, len(got[i]), len(tt.want[i]))
				}
				for j := range got[i] {
					if got[i][j] != tt.want[i][j] {
						t.Errorf("NewGrid(%d, %d)[%d][%d] = %v, ожидалось %v", tt.rows, tt.cols, i, j, got[i][j], tt.want[i][j])
					}
				}
			}
		})
	}
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Запрашиваем размер доски
	fmt.Print("Введите размер шахматной доски: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	size, err := strconv.Atoi(input)
	if err != nil || size <= 0 {
		fmt.Println("Ошибка: введите положительное целое число")
		return
	}

	// Запрашиваем имена игроков
	fmt.Print("Введите имя первого игрока (белые): ")
	player1, _ := reader.ReadString('\n')
	player1 = strings.TrimSpace(player1)
	if player1 == "" {
		player1 = "Игрок 1"
	}

	fmt.Print("Введите имя второго игрока (чёрные): ")
	player2, _ := reader.ReadString('\n')
	player2 = strings.TrimSpace(player2)
	if player2 == "" {
		player2 = "Игрок 2"
	}

	fmt.Println()

	// Создаем и выводим доску
	board := createChessBoard(size, player1, player2)
	fmt.Print(board)
}

// createChessBoard создает строку с шахматной доской заданного размера
func createChessBoard(size int, player1, player2 string) string {
	// Переменная для хранения всей доски
	var result string

	// Unicode фигуры
	whiteFigures := []string{"♖", "♘", "♗", "♕", "♔", "♗", "♘", "♖"} // белые
	blackFigures := []string{"♜", "♞", "♝", "♛", "♚", "♝", "♞", "♜"} // чёрные
	whitePawn := "♙"                                                 // белая пешка
	blackPawn := "♟"                                                 // чёрная пешка

	// Буквы для столбцов
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

	// Выводим буквы столбцов сверху
	result += "   "
	for j := 0; j < size; j++ {
		if j < len(letters) {
			result += " " + string(letters[j]) + " "
		} else {
			result += " ? "
		}
	}
	result += "\n"

	// Внешний цикл - перебираем строки (ряды) доски
	for i := 0; i < size; i++ {
		// Номер строки слева
		result += fmt.Sprintf("%2d ", size-i)

		// Внутренний цикл - перебираем столбцы в текущей строке
		for j := 0; j < size; j++ {
			// Проверяем четность суммы индексов строки и столбца
			if (i+j)%2 == 0 {
				result += "\033[48;5;255m" // светлый фон
			} else {
				result += "\033[48;5;240m" // тёмный фон
			}

			// Определяем какую фигуру поставить
			var figure string
			if i == 0 {
				// Верхний ряд - чёрные фигуры
				idx := j % len(blackFigures)
				figure = blackFigures[idx]
			} else if i == 1 {
				// Второй ряд - чёрные пешки
				figure = blackPawn
			} else if i == size-2 {
				// Предпоследний ряд - белые пешки
				figure = whitePawn
			} else if i == size-1 {
				// Нижний ряд - белые фигуры
				idx := j % len(whiteFigures)
				figure = whiteFigures[idx]
			} else {
				// Пустые клетки
				figure = " "
			}

			result += " " + figure + " "
			result += "\033[0m" // сброс цвета
		}

		// Номер строки справа
		result += fmt.Sprintf("%2d", size-i)

		// Имена игроков сбоку
		if i == size/2-1 {
			result += "  " + player1 + " (белые)"
		} else if i == size/2 {
			result += "  " + player2 + " (чёрные)"
		}

		result += "\n"
	}

	// Выводим буквы столбцов снизу
	result += "   "
	for j := 0; j < size; j++ {
		if j < len(letters) {
			result += " " + string(letters[j]) + " "
		} else {
			result += " ? "
		}
	}
	result += "\n"

	// Возвращаем готовую строку с доской
	return result
}
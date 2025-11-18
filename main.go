package main

import "fmt"

// Матрица 2x2
type Matrix2x2 [2][2]int

// Матрица 3x3
type Matrix3x3 [3][3]int

// Структура для работы с матрицами
type MatrixOperations struct{}

// Функции для матриц 2x2
func (m MatrixOperations) Add2x2(a, b Matrix2x2) Matrix2x2 {
	var result Matrix2x2
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			result[i][j] = a[i][j] + b[i][j]
		}
	}
	return result
}

func (m MatrixOperations) Multiply2x2ByScalar(a Matrix2x2, scalar int) Matrix2x2 {
	var result Matrix2x2
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			result[i][j] = a[i][j] * scalar
		}
	}
	return result
}

func (m MatrixOperations) Multiply2x2(a, b Matrix2x2) Matrix2x2 {
	var result Matrix2x2
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				result[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return result
}

// Функции для матриц 3x3
func (m MatrixOperations) Add3x3(a, b Matrix3x3) Matrix3x3 {
	var result Matrix3x3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			result[i][j] = a[i][j] + b[i][j]
		}
	}
	return result
}

func (m MatrixOperations) Multiply3x3ByScalar(a Matrix3x3, scalar int) Matrix3x3 {
	var result Matrix3x3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			result[i][j] = a[i][j] * scalar
		}
	}
	return result
}

func (m MatrixOperations) Multiply3x3(a, b Matrix3x3) Matrix3x3 {
	var result Matrix3x3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				result[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return result
}

// Функции для ввода данных
type InputHandler struct{}

func (ih InputHandler) ReadMatrix2x2(name string) Matrix2x2 {
	var matrix Matrix2x2
	fmt.Printf("=== Ввод матрицы %s 2x2 ===\n", name)
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			fmt.Printf("Элемент [%d][%d]: ", i+1, j+1)
			fmt.Scan(&matrix[i][j])
		}
	}
	return matrix
}

func (ih InputHandler) ReadMatrix3x3(name string) Matrix3x3 {
	var matrix Matrix3x3
	fmt.Printf("=== Ввод матрицы %s 3x3 ===\n", name)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Printf("Элемент [%d][%d]: ", i+1, j+1)
			fmt.Scan(&matrix[i][j])
		}
	}
	return matrix
}

func (ih InputHandler) ReadScalar() int {
	var scalar int
	fmt.Print("Введите скаляр: ")
	fmt.Scan(&scalar)
	return scalar
}

// Функции для вывода данных
type OutputHandler struct{}

func (oh OutputHandler) PrintMatrix2x2(name string, m Matrix2x2) {
	fmt.Printf("=== Матрица %s ===\n", name)
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			fmt.Printf("%d\t", m[i][j])
		}
		fmt.Println()
	}
	fmt.Println()
}

func (oh OutputHandler) PrintMatrix3x3(name string, m Matrix3x3) {
	fmt.Printf("=== Матрица %s ===\n", name)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Printf("%d\t", m[i][j])
		}
		fmt.Println()
	}
	fmt.Println()
}

func (oh OutputHandler) PrintMenu() {
	fmt.Println("=== КАЛЬКУЛЯТОР МАТРИЦ ===")
	fmt.Println("1. Операции с матрицами 2x2")
	fmt.Println("2. Операции с матрицами 3x3")
	fmt.Println("0. Выход")
	fmt.Print("Выберите опцию: ")
}

func (oh OutputHandler) PrintSubMenu(matrixType string) {
	fmt.Printf("=== ОПЕРАЦИИ С МАТРИЦАМИ %s ===\n", matrixType)
	fmt.Println("1. Сложение матриц")
	fmt.Println("2. Умножение на скаляр")
	fmt.Println("3. Умножение матриц")
	fmt.Println("0. Назад")
	fmt.Print("Выберите операцию: ")
}

// Главный менеджер программы
type MatrixCalculator struct {
	operations MatrixOperations
	input      InputHandler
	output     OutputHandler
}

func (mc *MatrixCalculator) Run2x2Operations() {
	for {
		mc.output.PrintSubMenu("2x2")
		var choice int
		fmt.Scan(&choice)
		switch choice {
		case 1:
			// Сложение матриц 2x2
			matrixA := mc.input.ReadMatrix2x2("A")
			matrixB := mc.input.ReadMatrix2x2("B")
			result := mc.operations.Add2x2(matrixA, matrixB)

			mc.output.PrintMatrix2x2("A", matrixA)
			mc.output.PrintMatrix2x2("B", matrixB)
			mc.output.PrintMatrix2x2("A + B", result)

		case 2:
			// Умножение на скаляр 2x2
			matrixA := mc.input.ReadMatrix2x2("A")
			scalar := mc.input.ReadScalar()
			result := mc.operations.Multiply2x2ByScalar(matrixA, scalar)

			mc.output.PrintMatrix2x2("A", matrixA)
			fmt.Printf("Скаляр: %d\n", scalar)
			mc.output.PrintMatrix2x2("A × скаляр", result)

		case 3:
			// Умножение матриц 2x2
			matrixA := mc.input.ReadMatrix2x2("A")
			matrixB := mc.input.ReadMatrix2x2("B")
			result := mc.operations.Multiply2x2(matrixA, matrixB)

			mc.output.PrintMatrix2x2("A", matrixA)
			mc.output.PrintMatrix2x2("B", matrixB)
			mc.output.PrintMatrix2x2("A × B", result)

		case 0:
			return
		default:
			fmt.Println("Неверный выбор! Попробуйте снова.")
		}
	}
}

func (mc *MatrixCalculator) Run3x3Operations() {
	for {
		mc.output.PrintSubMenu("3x3")
		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			// Сложение матриц 3x3
			matrixA := mc.input.ReadMatrix3x3("A")
			matrixB := mc.input.ReadMatrix3x3("B")
			result := mc.operations.Add3x3(matrixA, matrixB)

			mc.output.PrintMatrix3x3("A", matrixA)
			mc.output.PrintMatrix3x3("B", matrixB)
			mc.output.PrintMatrix3x3("A + B", result)

		case 2:
			// Умножение на скаляр 3x3
			matrixA := mc.input.ReadMatrix3x3("A")
			scalar := mc.input.ReadScalar()
			result := mc.operations.Multiply3x3ByScalar(matrixA, scalar)

			mc.output.PrintMatrix3x3("A", matrixA)
			fmt.Printf("Скаляр: %d\n", scalar)
			mc.output.PrintMatrix3x3("A × скаляр", result)

		case 3:
			// Умножение матриц 3x3
			matrixA := mc.input.ReadMatrix3x3("A")
			matrixB := mc.input.ReadMatrix3x3("B")
			result := mc.operations.Multiply3x3(matrixA, matrixB)

			mc.output.PrintMatrix3x3("A", matrixA)
			mc.output.PrintMatrix3x3("B", matrixB)
			mc.output.PrintMatrix3x3("A × B", result)

		case 0:
			return
		default:
			fmt.Println("Неверный выбор! Попробуйте снова.")
		}
	}
}

func (mc *MatrixCalculator) Run() {
	for {
		mc.output.PrintMenu()
		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			mc.Run2x2Operations()
		case 2:
			mc.Run3x3Operations()
		case 0:
			fmt.Println("До свидания!")
			return
		default:
			fmt.Println("Неверный выбор! Попробуйте снова.")
		}
	}
}

func main() {
	calculator := MatrixCalculator{
		operations: MatrixOperations{},
		input:      InputHandler{},
		output:     OutputHandler{},
	}

	calculator.Run()
}

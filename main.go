package main

import (
	"finance-manager/filters"
	"finance-manager/models"
	"finance-manager/storage"
	"fmt"
	"os"
	"time"
)

func main() {
	// unlimitedAddOperations()
	// inputChan := make(chan int)
	// outputChan := make(chan int)

	// go func() {
	// 	for i := 1; i < 5; i++ {
	// 		inputChan <- i
	// 	}
	// 	close(inputChan)
	// }()

	// go func() {
	// 	for query := range inputChan {
	// 		result := query * 2
	// 		outputChan <- result
	// 	}
	// 	close(outputChan)

	// }()

	// for result := range outputChan {
	// 	fmt.Printf("Результат %d\n", result)
	// }

	// fmt.Println("Операции:")
	fmt.Println(ExtraPerfect(29))
}

func acquaintance() {
	var name string
	var age int
	var amount float64

	fmt.Println("Введите ваше имя:")
	fmt.Scan(&name)
	fmt.Println("Введите ваш возраст:")
	fmt.Scan(&age)
	fmt.Println("Введите ваш баланс:")
	fmt.Scan(&amount)

	fmt.Printf("Имя: %s \n", name)
	fmt.Printf("Возраст: %d лет \n", age)
	fmt.Printf("Текущий баланс: %.f \n", amount)
}

func freeMoney() {
	var income int
	var expenditure int

	fmt.Println("Введите сумму дохода:")
	fmt.Scan(&income)
	fmt.Println("Введите сумму расхода:")
	fmt.Scan(&expenditure)

	if expenditure > income {
		fmt.Println("Внимание: расходы превышают доходы")
	} else {
		fmt.Printf("Итог: %d руб.", income-expenditure)
	}
}

func expenditureCategory(x int) {
	if x <= 1000 {
		fmt.Println("Мелкие расходы")
	} else if x > 1000 && x <= 5000 {
		fmt.Println("обычные расходы")
	} else {
		fmt.Println("крупные расходы")
	}
}

func financialRecommendation() {
	var amount int
	var expenditure int

	fmt.Println("Введите ваш текущий баланс")
	fmt.Scan(&amount)
	fmt.Println("Введите планируемые расходы")
	fmt.Scan(&expenditure)

	percentAmount := (expenditure / amount) * 100

	if expenditure > amount {
		fmt.Println("недостаточно средств")
	} else if percentAmount >= 80 {
		fmt.Println("будьте осторожны, это крупная трата")
	} else {
		fmt.Println("Операция одобрена")
	}
}

func addOperations() {
	var amount int
	fmt.Println("Сколько операций вы хотите ввести?")
	fmt.Scan(&amount)

	var totalIncome int
	var totalExpenditure int
	var str string

	for i := 1; amount >= i; i++ {
		fmt.Printf("Операция %d:\n", i)
		fmt.Println("Выберите тип операции доход/расход")
		fmt.Scan(&str)
		if str == "Доход" || str == "доход" {
			var income int
			fmt.Println("Введите сумму дохода:")
			fmt.Scan(&income)
			totalIncome = totalIncome + income
		} else {
			var expenditure int
			fmt.Println("Введите сумму расхода:")
			fmt.Scan(&expenditure)
			totalExpenditure = totalExpenditure + expenditure
		}
	}

	fmt.Printf("Общая сумма доходов: %d", totalIncome)
	fmt.Printf("Общая сумма расходов: %d", totalExpenditure)
	fmt.Printf("Итоговый баланс: %d", totalIncome-totalExpenditure)
}

func unlimitedAddOperations() {
	var totalIncome float64
	var totalExpenditure float64
	var history []models.Operation
	var incomes []float64
	var expenditures []float64

	incomeChan := make(chan float64)
	expenditureChan := make(chan float64)

	loaded, err := storage.LoadOperationsFromFile("finance.json")
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("Файл с историей не найден. Начинаем с чистого листа")
		} else {
			fmt.Println("Ошибка загрузки", err)
		}
	} else {
		fmt.Println("История загружена!")
		history = loaded
	}

	go filters.CalculateTotalIncome(history, incomeChan)
	go filters.CalculateTotalExpenditure(history, expenditureChan)

	totalIncome = <-incomeChan
	totalExpenditure = <-expenditureChan

	for _, operation := range history {
		if operation.OperationType == "доход" {
			incomes = append(incomes, operation.Sum)
		} else {
			expenditures = append(expenditures, operation.Sum)
		}
	}

	for {
		var income float64
		var categoryIncome string
		var operationType string
		var expenditure float64
		var categoryExpenditure string

		fmt.Println("Введите тип операции (доход/расход) или 'стоп' для завершения:")
		fmt.Scan(&operationType)

		if operationType == "стоп" {
			break
		}

		if operationType == "доход" {

			fmt.Println("Введите сумму дохода:")
			fmt.Scan(&income)
			fmt.Println("Введите категорию дохода:")
			fmt.Scan(&categoryIncome)
			totalIncome += income

			newOperation := models.Operation{
				Sum:           income,
				OperationType: "доход",
				Category:      categoryIncome,
				Date:          "2025.11.01",
			}

			history = append(history, newOperation)
			incomes = append(incomes, income)
		} else if operationType == "расход" {

			fmt.Println("Введите сумму расхода:")
			fmt.Scan(&expenditure)
			fmt.Println("Введите категорию расхода:")
			fmt.Scan(&categoryExpenditure)
			totalExpenditure += expenditure

			newOperation := models.Operation{
				Sum:           expenditure,
				OperationType: "расход",
				Category:      categoryExpenditure,
				Date:          "2025.11.01",
			}
			history = append(history, newOperation)
			expenditures = append(expenditures, expenditure)
		} else {
			fmt.Println("Неизвестный тип операции. Используйте 'доход', 'расход' или 'стоп'")
		}
	}

	fmt.Printf("Общая сумма доходов: %f\n", totalIncome)
	fmt.Printf("Общая сумма расходов: %f\n", totalExpenditure)
	fmt.Printf("Итоговый баланс: %f\n", totalIncome-totalExpenditure)

	fmt.Println("Среднее расходы", averageValue(expenditures))
	fmt.Println("Среднее доходы", averageValue(incomes))

	choice := showFilterMenu()
	switch choice {
	case 1:
		fmt.Println("История операций:")
		for i, operations := range history {
			fmt.Printf("%d. %s категория: %s сумма: %.1f\n", i+1, operations.OperationType, operations.Category, operations.Sum)
		}
	case 2:
		if len(filters.FilterByType(history, "доход")) == 0 {
			fmt.Println("Операций с доходами не найдено.")
		} else {
			fmt.Println("История доходов:")
			for i, operations := range filters.FilterByType(history, "доход") {
				fmt.Printf("%d. %s категория: %s сумма: %.1f\n", i+1, operations.OperationType, operations.Category, operations.Sum)
			}
		}
	case 3:

		if len(filters.FilterByType(history, "расход")) == 0 {
			fmt.Println("Операций с расходами не найдено.")
		} else {
			fmt.Println("История расходов:")
			for i, operations := range filters.FilterByType(history, "расход") {
				fmt.Printf("%d. %s категория: %s сумма: %.1f\n", i+1, operations.OperationType, operations.Category, operations.Sum)
			}
		}
	case 4:
		fmt.Println("Функция в разработке...")
	case 5:
		var keyword string
		fmt.Println("Введите слово для поиска")
		fmt.Scan(&keyword)
		for i, operations := range filters.SearchByKeyword(history, keyword) {
			fmt.Printf("%d. %s категория: %s сумма: %.1f\n", i+1, operations.OperationType, operations.Category, operations.Sum)
		}
	case 6:
		var keySumOne, keySumTwo float64
		fmt.Println("Введите минимальную сумму для фильтрации")
		fmt.Scan(&keySumOne)
		fmt.Println("Введите максимальную сумму для фильтрации")
		fmt.Scan(&keySumTwo)
		for i, operations := range filters.SearchByKeysum(history, keySumOne, keySumTwo) {
			fmt.Printf("%d. %s категория: %s сумма: %.1f\n", i+1, operations.OperationType, operations.Category, operations.Sum)
		}
	}
	err = storage.SaveOperationsToFile(history, "finance.json")
	if err != nil {
		fmt.Print("Ошибка сохранения истории:", err)
	} else {
		fmt.Println("История сохранена!")
	}
}

func averageValue(x []float64) float64 {
	var operationsValue float64
	var totalOperations float64
	if len(x) == 0 {
		return 0
	}
	for _, operations := range x {
		operationsValue++
		totalOperations = totalOperations + operations
	}
	return totalOperations / operationsValue
}

func findMax(x []int) int {
	if len(x) == 0 {
		return 0
	}
	max := x[0]
	for _, value := range x {
		if value > max {
			max = value
		}
	}
	return max
}

func checkOperations(x []int) int {
	if len(x) == 0 {
		return 0
	}
	return len(x)
}

func showFilterMenu() int {
	var cmd int
	for {
		fmt.Println("Выберите действие в меню:")
		fmt.Println("1 - Показать все операции")
		fmt.Println("2 - Показать только доходы")
		fmt.Println("3 - Показать только расходы")
		fmt.Println("4 - Показать операции выше 1000 руб")
		fmt.Println("5 - Поиск операций по ключевому слову")
		fmt.Println("6 - Поиск операций по диапазону сумм")

		fmt.Scan(&cmd)

		if cmd >= 1 && cmd <= 6 {
			return cmd
		}
		fmt.Println("Ошибка. Пожалуйста введите число от 1 до 4")
	}
}

func printNumbers() {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
		time.Sleep(100 * time.Millisecond)
	}
}

func printLetters() {
	for i := 'a'; i <= 'e'; i++ {
		fmt.Println(string(i))
		time.Sleep(100 * time.Millisecond)
	}
}

func ExtraPerfect(n int) []int {
	var result []int
	for i := 1; n > i; i++ {
		query := i % 2
		if query == 1 {
			result = append(result, i)
			fmt.Println("Добавилось число", i)
		} else {
			fmt.Println("Не добавилось число", i)
		}
	}
	return result
}

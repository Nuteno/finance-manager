package filters

import (
	"finance-manager/models"
	"fmt"
	"strings"
)

func FilterByType(operations []models.Operation, filterType string) []models.Operation {
	var result []models.Operation
	for _, operation := range operations {
		if strings.HasPrefix(operation.OperationType, filterType) {
			result = append(result, operation)
		}
	}
	return result
}

func SearchByKeyword(operations []models.Operation, filterWord string) []models.Operation {
	var result []models.Operation
	for _, operation := range operations {
		lowerCategory := strings.ToLower(operation.Category)
		lowerType := strings.ToLower(operation.OperationType)
		lowerFilterWord := strings.ToLower(filterWord)
		if strings.Contains(lowerCategory, lowerFilterWord) {
			result = append(result, operation)
			continue
		} else if strings.Contains(lowerType, lowerFilterWord) {
			result = append(result, operation)
		}
	}
	return result
}

func SearchByKeysum(operations []models.Operation, filterSumOne float64, filterSumTwo float64) []models.Operation {
	var result []models.Operation
	for _, operation := range operations {
		if operation.Sum == 0 {
			fmt.Println("Некорректный формат операции:", operation)
			continue
		}

		if operation.Sum >= filterSumOne && operation.Sum <= filterSumTwo {
			result = append(result, operation)
		}
	}
	return result
}

func CalculateTotalIncome(operations []models.Operation, resultChan chan float64) {
	var totalIncome float64
	for _, operation := range operations {
		if strings.HasPrefix(operation.OperationType, "доход") {
			totalIncome += operation.Sum
		}
	}
	resultChan <- totalIncome
}

func CalculateTotalExpenditure(operations []models.Operation, resultChan chan float64) {
	var totalExpenditure float64
	for _, operation := range operations {
		if strings.HasPrefix(operation.OperationType, "расход") {
			totalExpenditure += operation.Sum
		}
	}
	resultChan <- totalExpenditure
}

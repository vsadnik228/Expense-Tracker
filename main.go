package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type Finance struct {
	ID          int             `json:"id"`
	Amount      decimal.Decimal `json:"amount"`
	Date        time.Time       `json:"date"`
	Description string          `json:"description"`
	Currency    string          `json:"currency"` // ISO код валюты
}

func (f Finance) CurrencySymbol() string {
	switch strings.ToUpper(f.Currency) {
	case "USD":
		return "$"
	case "RUB":
		return "₽"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	case "JPY":
		return "¥"
	default:
		return f.Currency
	}
}

type FinanceManager struct {
	FilePath string
	Finances []Finance
}

func (fm *FinanceManager) Load() error {
	data, err := os.ReadFile(fm.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			fm.Finances = []Finance{}
			return nil
		}
		return fmt.Errorf("ошибка чтения файла: %v", err)
	}

	err = json.Unmarshal(data, &fm.Finances)
	if err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %v", err)
	}
	return nil
}

func (fm *FinanceManager) Save() error {
	data, err := json.MarshalIndent(fm.Finances, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка сериализации: %v", err)
	}

	err = os.WriteFile(fm.FilePath, data, 0644)
	if err != nil {
		return fmt.Errorf("ошибка записи файла: %v", err)
	}
	return nil
}

func (fm *FinanceManager) nextID() int {
	maxID := 0
	for _, finance := range fm.Finances {
		if finance.ID > maxID {
			maxID = finance.ID
		}
	}
	return maxID + 1
}

func (fm *FinanceManager) Add(description string, amount decimal.Decimal, currency string) {
	description = strings.TrimSpace(description)
	currency = strings.ToUpper(strings.TrimSpace(currency))

	if description == "" {
		fmt.Println("Описание расхода не может быть пустым.")
		return
	}
	if amount.Cmp(decimal.Zero) <= 0 {
		fmt.Println("Сумма расхода должна быть положительным числом.")
		return
	}
	if currency == "" {
		fmt.Println("Валюта не может быть пустой.")
		return
	}

	id := fm.nextID()
	fm.Finances = append(fm.Finances, Finance{
		ID:          id,
		Amount:      amount,
		Description: description,
		Date:        time.Now(),
		Currency:    currency,
	})
	fmt.Printf("Расход '%s' (%s %s) успешно добавлен с ID %d.\n", description, amount.StringFixed(2), currency, id)
}

func (fm *FinanceManager) List() {
	if len(fm.Finances) == 0 {
		fmt.Println("Список расходов пуст.")
		return
	}
	fmt.Println("\nСписок расходов:")
	fmt.Printf("%-6s %-12s %-40s %-15s %-8s\n", "ID", "Дата", "Описание", "Сумма", "Валюта")

	for _, finance := range fm.Finances {
		fmt.Printf(
			"%-6d %-12s %-40s %-15s %-8s\n",
			finance.ID,
			finance.Date.Format("02.01.2006"),
			finance.Description,
			finance.Amount.StringFixed(2)+" "+finance.CurrencySymbol(),
			finance.Currency,
		)
	}
}

func (fm *FinanceManager) Summary() {
	if len(fm.Finances) == 0 {
		fmt.Println("Список расходов пуст.")
		return
	}

	sums := make(map[string]decimal.Decimal)
	for _, finance := range fm.Finances {
		curr := strings.ToUpper(finance.Currency)
		sums[curr] = sums[curr].Add(finance.Amount)
	}
	fmt.Println("Итоговые суммы по валютам:")
	for curr, sum := range sums {
		fmt.Printf("  %s: %s %s\n", curr, sum.StringFixed(2), Finance{Currency: curr}.CurrencySymbol())
	}
}

func (fm *FinanceManager) Delete(id int) error {
	for i, finance := range fm.Finances {
		if finance.ID == id {
			fm.Finances = append(fm.Finances[:i], fm.Finances[i+1:]...)
			fmt.Printf("Расход с ID %d успешно удалён.\n", id)
			return nil
		}
	}
	return errors.New("расход с таким ID не найден")
}

func (fm *FinanceManager) Update(id int, newAmount decimal.Decimal, newCurrency string) error {
	newCurrency = strings.ToUpper(strings.TrimSpace(newCurrency))
	if newAmount.Cmp(decimal.Zero) <= 0 {
		return errors.New("сумма расхода должна быть положительным числом")
	}
	if newCurrency == "" {
		return errors.New("валюта не может быть пустой")
	}

	for i, finance := range fm.Finances {
		if finance.ID == id {
			fm.Finances[i].Amount = newAmount
			fm.Finances[i].Currency = newCurrency
			fmt.Printf("Расход с ID %d обновлён.\n", id)
			return nil
		}
	}
	return errors.New("расход с таким ID не найден")
}

func printMenu() {
	fmt.Println("\nВыберите действие:")
	fmt.Println("1. Добавить расход")
	fmt.Println("2. Показать все расходы")
	fmt.Println("3. Удалить расход")
	fmt.Println("4. Обновить расход")
	fmt.Println("5. Узнать сумму всех расходов")
	fmt.Println("6. Выйти")
	fmt.Print("> ")
}

func inputID(scanner *bufio.Scanner) (int, error) {
	fmt.Print("Введите ID расхода: ")
	if !scanner.Scan() {
		return 0, errors.New("ошибка ввода")
	}
	idStr := strings.TrimSpace(scanner.Text())
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return 0, errors.New("некорректный формат или отрицательное значение ID")
	}
	return id, nil
}

func inputAmount(scanner *bufio.Scanner) (decimal.Decimal, error) {
	fmt.Print("Введите сумму расхода (например, 1234.56): ")
	if !scanner.Scan() {
		return decimal.Zero, errors.New("ошибка ввода")
	}
	amountStr := strings.TrimSpace(scanner.Text())
	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return decimal.Zero, errors.New("некорректный формат суммы")
	}
	if amount.Cmp(decimal.Zero) <= 0 {
		return decimal.Zero, errors.New("сумма должна быть положительным числом")
	}
	return amount, nil
}

func inputCurrency(scanner *bufio.Scanner) (string, error) {
	fmt.Print("Введите валюту (код, например, RUB, USD): ")
	if !scanner.Scan() {
		return "", errors.New("ошибка ввода валюты")
	}
	curr := strings.ToUpper(strings.TrimSpace(scanner.Text()))
	if curr == "" {
		return "", errors.New("валюта не может быть пустой")
	}
	return curr, nil
}

func main() {
	manager := FinanceManager{FilePath: "Finances.json"}

	if err := manager.Load(); err != nil {
		fmt.Printf("Ошибка загрузки файла: %v\n", err)
		return
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		printMenu()
		if !scanner.Scan() {
			fmt.Println("\nЗавершение работы.")
			break
		}
		option := strings.TrimSpace(scanner.Text())

		switch option {
		case "1": // Добавить расход
			fmt.Print("Введите описание расхода: ")
			if !scanner.Scan() {
				fmt.Println("Ошибка ввода")
				continue
			}
			description := strings.TrimSpace(scanner.Text())

			amount, err := inputAmount(scanner)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}

			currency, err := inputCurrency(scanner)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}

			manager.Add(description, amount, currency)
			if err := manager.Save(); err != nil {
				fmt.Printf("Ошибка сохранения: %v\n", err)
			}

		case "2": // Показать все расходы
			manager.List()

		case "3": // Удалить расход
			id, err := inputID(scanner)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			if err := manager.Delete(id); err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				if err := manager.Save(); err != nil {
					fmt.Printf("Ошибка сохранения: %v\n", err)
				}
			}

		case "4": // Обновить расход
			id, err := inputID(scanner)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			amount, err := inputAmount(scanner)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			currency, err := inputCurrency(scanner)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			if err := manager.Update(id, amount, currency); err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				if err := manager.Save(); err != nil {
					fmt.Printf("Ошибка сохранения: %v\n", err)
				}
			}

		case "5": // Итоговая сумма
			manager.Summary()

		case "6": // Выход
			fmt.Println("Выход...")
			if err := manager.Save(); err != nil {
				fmt.Printf("Ошибка сохранения: %v\n", err)
			}
			return

		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Ошибка чтения ввода: %v\n", err)
	}
}

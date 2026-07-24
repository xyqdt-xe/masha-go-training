package main

import "fmt"

func main() {

	var name string
	var age int

	fmt.Println("Введите имя:")
	fmt.Scanln(&name)

	fmt.Println("Введите возраст:")
	_, err := fmt.Scanln(&age)
	if err != nil {
		fmt.Println("oшибка ввода возраста:", err)
		return
	}

	if age < 18 {
		fmt.Printf("Привет, Маша. Тебе меньше 18.\n")
	} else {
		fmt.Printf("Привет,Маша . Ты совершеннолетняя.\n")
	}
}

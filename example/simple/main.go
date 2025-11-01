package main

import (
	"fmt"

	"github.com/sqweek/dialog"
)

func main() {
	dialog.Message("%s", "Please select a file").Title("Hello world!").Info()
	ismen, err := dialog.Message("%s", "What is your gender?").Title("Ask Gender").YesNoCustom("Men", "Women")
	if err != nil {
		fmt.Println("ismen Error:", err)
	}
	fmt.Println("YesNoCustom--ismen:", ismen)
	file, err := dialog.File().Title("Save As").Filter("All Files", "*").Save()
	fmt.Println(file)
	fmt.Println("Error:", err)
	dialog.Message("You chose file: %s", file).Title("Goodbye world!").Error()
	dialog.Directory().Title("Now find a dir").Browse()
}

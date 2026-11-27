package main

import (
	"fmt"
	"strconv"
)

func main() {
	numeroStr := "42"
	numeroInt, err := strconv.Atoi(numeroStr)
	if err != nil {
		fmt.Println("Error al convertir:", err)
		return
	}

	fmt.Println("Número convertido:", numeroInt)
}

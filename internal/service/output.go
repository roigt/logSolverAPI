package service

import (
	"fmt"
)

const (
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Reset  = "\033[0m"
	Orange = "\033[38;5;208m"
)

func Display(results <-chan Analysis) {
	for res := range results {
		fmt.Println("===================================")
		fmt.Println(Red + "ERROR détectée:" + Reset)
		fmt.Println(Yellow + res.Message + Reset)
		fmt.Println(Orange + "Cause: " + Reset + res.Cause)
		fmt.Println(Green + "Fix: " + Reset + res.Fix)
		fmt.Println("===================================")
	}
}

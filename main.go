package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func green(s string) string {
	return "\033[32m" + s + "\033[0m"
}
func red(s string) string {
	return "\033[31m" + s + "\033[0m"
}
func yellow(s string) string {
	return "\033[93m" + s + "\033[0m"
}

type color int

const (
	Rouge color = iota
	Vert
	Jaune
	Reset
)

type WordObj struct {
	Word     string `json:"word"`
	Length   int    `json:"length"`
	Category string `json:"category"`
	Language string `json:"language"`
}

func fetchWord() (string, error) {
	url := "https://random-words-api.kushcreates.com/api?language=fr&length=5&type=uppercase&words=1"
	resp, err := http.Get(url)
	if err != nil {
		log.Fatalln("error while fetching")
	}
	defer resp.Body.Close()
	var words [1]WordObj
	json.NewDecoder(resp.Body).Decode(&words)
	return words[0].Word, nil
}

func render(guess string, result [5]color) {
	splittedGuess := []rune(strings.ToUpper(guess))
	for i, r := range result {
		letter := string(splittedGuess[i])
		switch r {
		case Vert:
			fmt.Print(green(letter), " ")
		case Jaune:
			fmt.Print(yellow(letter), " ")
		default:
			fmt.Print(red(letter), " ")
		}
	}
}

func evaluate(guess []rune, solution string) [5]color {
	var checked [5]bool
	var result [5]color
	splittedWord := []rune(strings.ToUpper(solution))

	//cherche les lettres bien placé
	for i := 0; i < len(splittedWord); i++ {
		if splittedWord[i] == guess[i] {
			result[i] = Vert
			checked[i] = true
		}
	}
	for i := 0; i < len(splittedWord); i++ {
		if result[i] == Vert {
			continue
		}
		for j := 0; j < len(splittedWord); j++ {
			if guess[i] == splittedWord[j] && !checked[j] {
				result[i] = Jaune
				checked[j] = true
				break
			}
		}
	}

	return result
}

func main() {
	fmt.Println("Bienvenue dans le wordle terminal !")
	fmt.Println("Vous cherchez un mot de 5 lettres en Français avec 5 essais")
	tries := 5
	countTries := 0
	solution, err := fetchWord()
	if err != nil {
		log.Fatalln("erreur de récupération")
	}

	var guess string

	for countTries < tries {
		fmt.Println("Devinez le mot du jour")
		fmt.Scanln(&guess)

		splittedGuess := []rune(strings.ToUpper(guess))

		if len(splittedGuess) != 5 {
			fmt.Println("Le mot doit faire 5 lettres")
			continue
		}

		if strings.ToUpper(guess) == solution {
			fmt.Println("🎉🎉🎉Félicitation tu as trouvé le mot🎉🎉🎉")
			fmt.Println(green(strings.ToUpper(solution)))
			return
		} else {
			result := evaluate(splittedGuess, solution)
			render(guess, result)
			fmt.Println()
			countTries++
		}
	}
	fmt.Println("Tu n'as pas trouvé la solution ! Le mot était", solution)
}

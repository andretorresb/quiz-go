package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Question struct {
	Text    string
	Options []string
	Answer  int
}

type GameState struct {
	Name      string
	Points    int
	Questions []Question
}

func (g *GameState) Init() {
	fmt.Println("Seja bem-vindo(a) ao Quiz!")
	fmt.Println("Escreva seu nome:")
	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')

	if err != nil {
		panic("Erro ao ler o nome")
	}

	g.Name = name

	fmt.Printf("Vamos ao jogo %s", g.Name)
}

func (g *GameState) ProccessCSV() {
	f, err := os.Open("quiz.csv")
	if err != nil {
		panic("erro ao ler arquivo")
	}

	defer f.Close()

	reader := csv.NewReader(f)
	reader.Comma = ';'

	records, err := reader.ReadAll()
	if err != nil {
		panic("Error ao ler csv")

	}

	for index, record := range records {
		if index > 0 {
			correctAnswer, _ := toInt(record[5])
			question := Question{
				Text:    record[0],
				Options: record[1:5],
				Answer:  correctAnswer,
			}

			g.Questions = append(g.Questions, question)
		}

	}

}

func (g *GameState) Run() {
	// Exibir a pergunta pro usuarios
	for index, question := range g.Questions {
		fmt.Printf("\033[33m %d. %s \033[0m\n", index+1, question.Text)

		// vamos iterar sobre as opcoes que temos no game state
		// e exibir no terminal para o usuario

		for j, option := range question.Options {
			fmt.Printf("[%d] %s\n", j+1, option)
		}

		fmt.Println("Digite uma alternativa")

		//vamos coletar entrada dos usuarios
		// validar o caractere que foi inserido
		// se for errado o usuario precisa inserir novamente

		var answer int
		var err error

		for {
			reader := bufio.NewReader(os.Stdin)
			read, _ := reader.ReadString('\n')

			answer, err = toInt(strings.TrimSpace(read))

			if err != nil {
				fmt.Println(err.Error())
				continue
			}
			break
		}

		//validar a resposta
		//exibir mensagem de acerto ou erro
		//calcular pontuação

		if answer == question.Answer {
			fmt.Println("Parabéns, você acertou!")
			g.Points += 10
		} else {
			fmt.Println("Que pena, você errou!")
			fmt.Println("------------------------------------")
		}
	}

}

func main() {
	game := &GameState{Points: 0}
	go game.ProccessCSV()
	game.Init()
	game.Run()

	fmt.Printf("Você finalizou o jogo com %d pontos\n", game.Points)

}

func toInt(s string) (int, error) {
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("não é permitido caractere diferente de numero, insere novamente")
	}
	return i, nil
}

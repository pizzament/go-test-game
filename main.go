package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

type Difficulty struct {
	name       string
	maxNumber  int
	maxGuesses int
}

var difficulties = map[string]Difficulty{
	"1": {"Easy", 50, 10},
	"2": {"Medium", 100, 7},
	"3": {"Hard", 200, 5},
}

func main() {
	rand.Seed(time.Now().UnixNano())
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("🎮 Welcome to the Number Guessing Game! 🎮")
	fmt.Println("==========================================")

	totalScore := 0
	round := 1

	for {
		fmt.Printf("\n--- Round %d ---\n", round)
		difficulty := chooseDifficulty(reader)
		score := playRound(reader, difficulty)

		if score > 0 {
			totalScore += score
			fmt.Printf("✨ Round score: %d points\n", score)
			fmt.Printf("📊 Total score: %d points\n", totalScore)
		}

		fmt.Print("\nPlay another round? (y/n): ")
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response != "y" && response != "yes" {
			break
		}
		round++
	}

	fmt.Printf("\n🎉 Game Over! Final Score: %d points 🎉\n", totalScore)
	fmt.Println("Thanks for playing!")
}

func chooseDifficulty(reader *bufio.Reader) Difficulty {
	fmt.Println("\nChoose difficulty:")
	fmt.Println("1. Easy (1-50, 10 guesses)")
	fmt.Println("2. Medium (1-100, 7 guesses)")
	fmt.Println("3. Hard (1-200, 5 guesses)")
	fmt.Print("Enter choice (1-3): ")

	for {
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		if diff, ok := difficulties[choice]; ok {
			fmt.Printf("\n🎯 %s mode selected!\n", diff.name)
			return diff
		}
		fmt.Print("Invalid choice. Please enter 1, 2, or 3: ")
	}
}

func playRound(reader *bufio.Reader, difficulty Difficulty) int {
	target := rand.Intn(difficulty.maxNumber) + 1
	guessesLeft := difficulty.maxGuesses

	fmt.Printf("I'm thinking of a number between 1 and %d.\n", difficulty.maxNumber)
	fmt.Printf("You have %d guesses. Good luck!\n", difficulty.maxGuesses)

	for guessesLeft > 0 {
		fmt.Printf("\n💭 Guesses remaining: %d\n", guessesLeft)
		fmt.Print("Your guess: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		guess, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("❌ Please enter a valid number!")
			continue
		}

		if guess < 1 || guess > difficulty.maxNumber {
			fmt.Printf("❌ Please enter a number between 1 and %d!\n", difficulty.maxNumber)
			continue
		}

		guessesLeft--

		if guess == target {
			fmt.Println("\n🎊 Congratulations! You guessed it! 🎊")
			score := calculateScore(difficulty, guessesLeft)
			return score
		} else if guess < target {
			difference := target - guess
			fmt.Print("📈 Too low! ")
			giveHint(difference, difficulty.maxNumber)
		} else {
			difference := guess - target
			fmt.Print("📉 Too high! ")
			giveHint(difference, difficulty.maxNumber)
		}
	}

	fmt.Printf("\n💥 Out of guesses! The number was %d.\n", target)
	return 0
}

func giveHint(difference, maxNumber int) {
	percentage := float64(difference) / float64(maxNumber) * 100

	if percentage < 5 {
		fmt.Println("🔥 You're extremely close!")
	} else if percentage < 10 {
		fmt.Println("♨️  You're very close!")
	} else if percentage < 20 {
		fmt.Println("👍 You're getting warm!")
	} else {
		fmt.Println("❄️  You're cold...")
	}
}

func calculateScore(difficulty Difficulty, guessesLeft int) int {
	baseScore := difficulty.maxNumber
	bonusPerGuess := 10
	bonus := (guessesLeft + 1) * bonusPerGuess
	return baseScore + bonus
}

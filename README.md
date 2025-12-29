# 🎮 Number Guessing Game

A fun, interactive number guessing game written in Go!

## Features

- **Three Difficulty Levels**
  - Easy: Guess a number between 1-50 with 10 attempts
  - Medium: Guess a number between 1-100 with 7 attempts
  - Hard: Guess a number between 1-200 with 5 attempts

- **Smart Hints**: Get feedback on how close you are to the target number
- **Score Tracking**: Earn points based on difficulty and remaining guesses
- **Multiple Rounds**: Play as many rounds as you want and accumulate your score

## How to Run

```bash
# Build the game
go build -o game main.go

# Run the game
./game
```

Or run directly:
```bash
go run main.go
```

## How to Play

1. Choose your difficulty level (1-3)
2. Try to guess the secret number
3. Use the hints to narrow down your guesses:
   - 🔥 Extremely close (within 5%)
   - ♨️ Very close (within 10%)
   - 👍 Getting warm (within 20%)
   - ❄️ Cold (far away)
4. Win points by guessing correctly - faster guesses earn bonus points!

## Scoring

- Base score: The maximum number for your difficulty level
- Bonus: 10 points for each remaining guess

Good luck and have fun! 🎉

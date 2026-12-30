package main

import (
	"fmt"
	"math/rand/v2"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Potty & Number")
	myWindow.Resize(fyne.NewSize(500, 220))
	myWindow.SetFixedSize(true)

	var computerGuess, guessesLeft int

	computerGuessLabel := widget.NewLabel("Click the button below to generate a number from 0 to 100")

	startGameButton := widget.NewButton("Generate a new number!", func() {
		computerGuess = rand.IntN(101)
		guessesLeft = 10

		computerGuessLabel.SetText("Secret number generated. Attempts left: 10")
	})

	guessDisplay := widget.NewLabel("Enter your first guess!")

	userGuessInput := widget.NewEntry()
	userGuessInput.SetPlaceHolder("Enter your guess: ")

	tryGuessButton := widget.NewButton("Guess", func() {
		userGuess := userGuessInput.Text

		computerGuessToInt := strconv.Itoa(computerGuess)

		if userGuess > computerGuessToInt {
			guessesLeft--

			sGuessLabel := fmt.Sprintf("Attempts left: %d", guessesLeft)
			computerGuessLabel.SetText(sGuessLabel)
			guessDisplay.SetText("Your number is higher than the secret number, try again! :)")
			return
		}

		if userGuess < computerGuessToInt {
			guessesLeft--

			sGuessLabel := fmt.Sprintf("Attempts left: %d", guessesLeft)
			computerGuessLabel.SetText(sGuessLabel)
			guessDisplay.SetText("Your number is lower than the secret number, try again! :)")
			return
		}

		if userGuess == computerGuessToInt {
			guessDisplay.SetText("Congratulations! You guessed the number!")
			return
		}
	})

	myWindow.SetContent(container.NewVBox(
		computerGuessLabel,
		startGameButton,
		guessDisplay,
		userGuessInput,
		tryGuessButton,
	),
	)

	myWindow.ShowAndRun()
}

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

	computerGuessLabel := widget.NewLabel("Click the button below to generate a number from 1 to 100")

	var userGuessInput *widget.Entry
	var tryGuessButton *widget.Button

	guessDisplay := widget.NewLabel("Enter your first guess!")

	startGameButton := widget.NewButton("Generate a new number!", func() {
		computerGuess = rand.IntN(100) + 1
		guessesLeft = 10
		tryGuessButton.Enable()
		userGuessInput.Enable()
		userGuessInput.SetText("")

		guessDisplay.SetText("Enter your first guess!")
		computerGuessLabel.SetText("Secret number generated. Attempts left: 10")
	})

	userGuessInput = widget.NewEntry()
	userGuessInput.SetPlaceHolder("Enter your guess: ")

	tryGuessButton = widget.NewButton("Guess", func() {
		userGuess := userGuessInput.Text

		userGuessToInt, err := strconv.Atoi(userGuess)
		if err != nil {
			guessDisplay.SetText("Invalid number!")
			return
		}

		switch {
		case userGuessToInt <= 0:
			guessDisplay.SetText("Please enter a number greater than 0")
			return

		case userGuessToInt > 100:
			guessDisplay.SetText("Number must be between 1 and 100")
			return

		case userGuessToInt > computerGuess:
			guessesLeft--
			if guessesLeft == 0 {
				computerGuessLabel.SetText("Attempts left: 0")
				sGuessLabel := fmt.Sprintf("Game over! The number was %d", computerGuess)
				guessDisplay.SetText(sGuessLabel)
				tryGuessButton.Disable()
				userGuessInput.Disable()
				return
			}

			sGuessLabel := fmt.Sprintf("Attempts left: %d", guessesLeft)
			computerGuessLabel.SetText(sGuessLabel)
			guessDisplay.SetText("Your number is higher than the secret number, try again! :)")
			return

		case userGuessToInt < computerGuess:
			guessesLeft--
			if guessesLeft == 0 {
				computerGuessLabel.SetText("Attempts left: 0")
				sGuessLabel := fmt.Sprintf("Game over! The number was %d", computerGuess)
				guessDisplay.SetText(sGuessLabel)
				tryGuessButton.Disable()
				userGuessInput.Disable()
				return
			}

			sGuessLabel := fmt.Sprintf("Attempts left: %d", guessesLeft)
			computerGuessLabel.SetText(sGuessLabel)
			guessDisplay.SetText("Your number is lower than the secret number, try again! :)")
			return

		case userGuessToInt == computerGuess:
			sGuessLabel := fmt.Sprintf("You win! You found %d in %d tries!", computerGuess, 10-guessesLeft+1)
			guessDisplay.SetText(sGuessLabel)
			tryGuessButton.Disable()
			userGuessInput.Disable()
			return
		}
	})

	userGuessInput.Disable()
	tryGuessButton.Disable()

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

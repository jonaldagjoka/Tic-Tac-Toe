package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
)

// variabla globale
var board [3][3]string
var boardMutex sync.Mutex
var usedSymbols = make(map[string]bool)
var symbolMutex sync.Mutex
var clients = make(map[net.Conn]bool)
var clientsMutex sync.Mutex
var currentTurn = "X"
var turnMutex sync.Mutex
var clientSymbols = make(map[net.Conn]string)
var clientSymbolsMutex sync.Mutex

func main() {

	initBoard()

	port := ":8080"
	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Server started at port", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error in Accept:", err)
			continue
		}
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	var player string
	defer func() {
		conn.Close()
		clientsMutex.Lock()
		delete(clients, conn)
		clientsMutex.Unlock()

		clientSymbolsMutex.Lock()
		delete(clientSymbols, conn)
		clientSymbolsMutex.Unlock()

		symbolMutex.Lock()
		delete(usedSymbols, player)
		symbolMutex.Unlock()

		fmt.Println("Client disconnected:", conn.RemoteAddr())
	}()

	clientsMutex.Lock()
	clients[conn] = true
	clientsMutex.Unlock()
	fmt.Println("Client connected:", conn.RemoteAddr())

	reader := bufio.NewReader(conn)

	// Zgjedh simbolin
	conn.Write([]byte("Choose your weapon (X or O):\n"))
	for {
		choice, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		choice = strings.TrimSpace(strings.ToUpper(choice))
		if choice != "X" && choice != "O" {
			conn.Write([]byte("Invalid symbol, try again:\n"))
			continue
		}
		symbolMutex.Lock()
		if usedSymbols[choice] {
			symbolMutex.Unlock()
			conn.Write([]byte("Symbol already taken, choose another:\n"))
			continue
		}
		usedSymbols[choice] = true
		symbolMutex.Unlock()

		player = choice

		clientSymbolsMutex.Lock()
		clientSymbols[conn] = player
		clientSymbolsMutex.Unlock()

		conn.Write([]byte("You chose " + player + "\n"))
		break
	}

	// Dergo board-in fillestar
	conn.Write([]byte("\nCurrent board:\n"))
	conn.Write([]byte(BoardToString()))
	conn.Write([]byte("Current turn: " + currentTurn + "\n\n"))

	// Loop per levizjet
	for {
		// Kontrollo nese eshte rradha e ketij lojtari
		turnMutex.Lock()
		isMyTurn := (player == currentTurn)
		turnMutex.Unlock()

		if isMyTurn {
			conn.Write([]byte("Enter your move (1-9):\n"))
		} else {
			conn.Write([]byte("Waiting for opponent's move...\n"))
		}

		msg, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		msg = strings.TrimSpace(msg)

		// Konverto numrin 1-9 ne row, col
		pos, err := strconv.Atoi(msg)
		if err != nil || pos < 1 || pos > 9 {
			conn.Write([]byte("Invalid input! Enter a number between 1 and 9\n"))
			continue
		}

		row := (pos - 1) / 3
		col := (pos - 1) % 3

		// Kontrollo nese eshte rradha e lojtarit
		turnMutex.Lock()
		if player != currentTurn {
			turnMutex.Unlock()
			conn.Write([]byte("Not your turn. Please wait.\n"))
			continue
		}
		turnMutex.Unlock()

		// Bej levizjen
		errMove := MakeMove(row, col, player)
		if errMove != nil {
			conn.Write([]byte("Cell already occupied, try again\n"))
			continue
		}

		// Ndrysho rradhen
		turnMutex.Lock()
		if currentTurn == "X" {
			currentTurn = "O"
		} else {
			currentTurn = "X"
		}
		turnMutex.Unlock()

		// Dergo board-in e perditesuar te te gjithe
		broadcast("\n--- Move made by " + player + " at position " + msg + " ---\n")
		broadcast(BoardToString())
		broadcast("Turn: " + currentTurn + "\n\n")

		// Kontrollo per fitore
		winner := CheckWin()
		if winner != "" {
			broadcast("\nPlayer " + winner + " wins!\n\n")

			// Disconnect vetem lojtarin qe humbi
			clientsMutex.Lock()
			clientSymbolsMutex.Lock()

			for c := range clients {
				if clientSymbols[c] != winner {
					// Ky eshte humesi
					c.Write([]byte("\nYou lost! Disconnecting...\n"))
					c.Close()
					delete(clients, c)
					delete(clientSymbols, c)

					symbolMutex.Lock()
					delete(usedSymbols, clientSymbols[c])
					symbolMutex.Unlock()
				} else {
					// Ky eshte fituesi
					c.Write([]byte("\nCongratulations! Waiting for new opponent...\n"))
				}
			}

			clientSymbolsMutex.Unlock()
			clientsMutex.Unlock()

			ResetGame()

			// Nese ky lojtari eshte fituesi, vazhdo te presesh per kundershtar te ri
			if player == winner {
				conn.Write([]byte("Waiting for opponent to join...\n"))
				continue
			} else {
				// Nese ky lojtari eshte humesi, del nga funksioni
				return
			}
		}
		if IsDraw() {
			broadcast("\nDraw! No winner.\n\n")
			broadcast("Game ended in a draw. Disconnecting both players...\n")
			ResetGame()
			return
		}
	}
}

func initBoard() {
	boardMutex.Lock()
	defer boardMutex.Unlock()
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			board[i][j] = " "
		}
	}
}

func PrintBoard() {
	for i := 0; i < 3; i++ {
		fmt.Printf(" %s | %s | %s \n", board[i][0], board[i][1], board[i][2])
		if i < 2 {
			fmt.Println("---+---+---")
		}
	}
}

func MakeMove(row int, col int, player string) error {
	boardMutex.Lock()
	defer boardMutex.Unlock()
	if board[row][col] != " " {
		return errors.New("Cell already occupied")
	}
	board[row][col] = player
	fmt.Println("\nBoard after move:")
	PrintBoard()
	return nil
}

func CheckWin() string {
	boardMutex.Lock()
	defer boardMutex.Unlock()

	// Kontrollo rreshtat
	for i := 0; i < 3; i++ {
		if board[i][0] != " " && board[i][0] == board[i][1] && board[i][1] == board[i][2] {
			return board[i][0]
		}
	}

	// Kontrollo kolonat
	for i := 0; i < 3; i++ {
		if board[0][i] != " " && board[0][i] == board[1][i] && board[1][i] == board[2][i] {
			return board[0][i]
		}
	}

	// Diagonalja kryesore
	if board[0][0] != " " && board[0][0] == board[1][1] && board[1][1] == board[2][2] {
		return board[0][0]
	}

	// Diagonalja dytesore
	if board[0][2] != " " && board[0][2] == board[1][1] && board[1][1] == board[2][0] {
		return board[0][2]
	}

	return ""
}

func broadcast(message string) {
	clientsMutex.Lock()
	defer clientsMutex.Unlock()
	for conn := range clients {
		conn.Write([]byte(message))
	}
}

func BoardToString() string {
	boardMutex.Lock()
	defer boardMutex.Unlock()

	var sb strings.Builder
	sb.WriteString("\n")

	// Krijo nje kopje te board-it me numrat per pozicionet boshe
	displayBoard := [3][3]string{}
	pos := 1
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i][j] == " " {
				displayBoard[i][j] = strconv.Itoa(pos)
			} else {
				displayBoard[i][j] = board[i][j]
			}
			pos++
		}
	}

	// Shfaq board-in
	for i := 0; i < 3; i++ {
		sb.WriteString(" ")
		sb.WriteString(displayBoard[i][0])
		sb.WriteString(" | ")
		sb.WriteString(displayBoard[i][1])
		sb.WriteString(" | ")
		sb.WriteString(displayBoard[i][2])
		sb.WriteString("\n")

		if i < 2 {
			sb.WriteString("---+---+---\n")
		}
	}
	sb.WriteString("\n")
	return sb.String()
}

func IsDraw() bool {
	boardMutex.Lock()
	defer boardMutex.Unlock()

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i][j] == " " {
				return false
			}
		}
	}
	return true
}

func ResetGame() {
	boardMutex.Lock()
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			board[i][j] = " "
		}
	}
	boardMutex.Unlock()

	turnMutex.Lock()
	currentTurn = "X"
	turnMutex.Unlock()

	symbolMutex.Lock()
	usedSymbols = make(map[string]bool)
	symbolMutex.Unlock()

	broadcast("Game reset! Starting new game...\n")
	broadcast(BoardToString())
	broadcast("Turn: X\n\n")
}

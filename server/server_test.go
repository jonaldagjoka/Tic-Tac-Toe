package main

import (
	"testing"
)

// Test per inicializimin e board-it
func TestInitBoard(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	defer boardMutex.Unlock()

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i][j] != " " {
				t.Errorf("Board[%d][%d] duhet te jete bosh, por eshte '%s'", i, j, board[i][j])
			}
		}
	}
}

// Test per levizjet e vlefshme
func TestMakeMove(t *testing.T) {
	initBoard()

	// Test levizje e sakte
	err := MakeMove(0, 0, "X")
	if err != nil {
		t.Errorf("MakeMove duhej te ishte e suksesshme, por dha error: %v", err)
	}

	boardMutex.Lock()
	if board[0][0] != "X" {
		t.Errorf("Board[0][0] duhet te jete 'X', por eshte '%s'", board[0][0])
	}
	boardMutex.Unlock()

	// Test levizje ne pozicion te zene
	err = MakeMove(0, 0, "O")
	if err == nil {
		t.Error("MakeMove duhej te jepte error per pozicion te zene")
	}
}

// Test per kontrollin e fitores - rreshti horizontal
func TestCheckWinHorizontal(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	board[0][0] = "X"
	board[0][1] = "X"
	board[0][2] = "X"
	boardMutex.Unlock()

	winner := CheckWin()
	if winner != "X" {
		t.Errorf("Fituesi duhet te jete 'X', por eshte '%s'", winner)
	}
}

// Test per kontrollin e fitores - kolona vertikale
func TestCheckWinVertical(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	board[0][1] = "O"
	board[1][1] = "O"
	board[2][1] = "O"
	boardMutex.Unlock()

	winner := CheckWin()
	if winner != "O" {
		t.Errorf("Fituesi duhet te jete 'O', por eshte '%s'", winner)
	}
}

// Test per kontrollin e fitores - diagonalja kryesore
func TestCheckWinDiagonalMain(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	board[0][0] = "X"
	board[1][1] = "X"
	board[2][2] = "X"
	boardMutex.Unlock()

	winner := CheckWin()
	if winner != "X" {
		t.Errorf("Fituesi duhet te jete 'X', por eshte '%s'", winner)
	}
}

// Test per kontrollin e fitores - diagonalja dytesore
func TestCheckWinDiagonalSecondary(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	board[0][2] = "O"
	board[1][1] = "O"
	board[2][0] = "O"
	boardMutex.Unlock()

	winner := CheckWin()
	if winner != "O" {
		t.Errorf("Fituesi duhet te jete 'O', por eshte '%s'", winner)
	}
}

// Test per kontrollin kur nuk ka fitues
func TestCheckWinNoWinner(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	board[0][0] = "X"
	board[0][1] = "O"
	board[0][2] = "X"
	boardMutex.Unlock()

	winner := CheckWin()
	if winner != "" {
		t.Errorf("Nuk duhet te kete fitues, por u gjet '%s'", winner)
	}
}

// Test per barazim (Draw)
func TestIsDraw(t *testing.T) {
	initBoard()

	// Mbush board-in por pa fitues
	boardMutex.Lock()
	board[0][0] = "X"
	board[0][1] = "O"
	board[0][2] = "X"
	board[1][0] = "X"
	board[1][1] = "X"
	board[1][2] = "O"
	board[2][0] = "O"
	board[2][1] = "X"
	board[2][2] = "O"
	boardMutex.Unlock()

	if !IsDraw() {
		t.Error("IsDraw() duhet te ktheje true, board-i eshte plot")
	}

	// Testo kur board-i nuk eshte plot
	initBoard()
	boardMutex.Lock()
	board[0][0] = "X"
	boardMutex.Unlock()

	if IsDraw() {
		t.Error("IsDraw() duhet te ktheje false, board-i nuk eshte plot")
	}
}

// Test per te gjitha pozicionet e board-it
func TestAllBoardPositions(t *testing.T) {
	initBoard()

	// Testo te gjitha 9 pozicionet
	positions := []struct{ row, col int }{
		{0, 0}, {0, 1}, {0, 2},
		{1, 0}, {1, 1}, {1, 2},
		{2, 0}, {2, 1}, {2, 2},
	}

	player := "X"
	for _, pos := range positions {
		err := MakeMove(pos.row, pos.col, player)
		if err != nil {
			t.Errorf("MakeMove(%d, %d) duhej te ishte e suksesshme", pos.row, pos.col)
		}

		boardMutex.Lock()
		if board[pos.row][pos.col] != player {
			t.Errorf("Board[%d][%d] duhet te jete '%s'", pos.row, pos.col, player)
		}
		boardMutex.Unlock()

		// Ndrysho lojtarin per te ardhmen
		if player == "X" {
			player = "O"
		} else {
			player = "X"
		}
	}
}

// Test per te gjitha kombinimet fituese
func TestAllWinningCombinations(t *testing.T) {
	testCases := []struct {
		name      string
		positions [][2]int
		player    string
	}{
		{"Rreshti 1", [][2]int{{0, 0}, {0, 1}, {0, 2}}, "X"},
		{"Rreshti 2", [][2]int{{1, 0}, {1, 1}, {1, 2}}, "O"},
		{"Rreshti 3", [][2]int{{2, 0}, {2, 1}, {2, 2}}, "X"},
		{"Kolona 1", [][2]int{{0, 0}, {1, 0}, {2, 0}}, "O"},
		{"Kolona 2", [][2]int{{0, 1}, {1, 1}, {2, 1}}, "X"},
		{"Kolona 3", [][2]int{{0, 2}, {1, 2}, {2, 2}}, "O"},
		{"Diagonale 1", [][2]int{{0, 0}, {1, 1}, {2, 2}}, "X"},
		{"Diagonale 2", [][2]int{{0, 2}, {1, 1}, {2, 0}}, "O"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			initBoard()

			boardMutex.Lock()
			for _, pos := range tc.positions {
				board[pos[0]][pos[1]] = tc.player
			}
			boardMutex.Unlock()

			winner := CheckWin()
			if winner != tc.player {
				t.Errorf("%s: Fituesi duhet te jete '%s', por eshte '%s'",
					tc.name, tc.player, winner)
			}
		})
	}
}

// Test per PrintBoard (coverage)
func TestPrintBoard(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	board[0][0] = "X"
	board[1][1] = "O"
	board[2][2] = "X"
	boardMutex.Unlock()

	PrintBoard()
}

// Test per broadcast (mock test - vetem per structure)
func TestBroadcastStructure(t *testing.T) {

	clientsMutex.Lock()
	initialClients := len(clients)
	clientsMutex.Unlock()

	broadcast("Test message\n")

	clientsMutex.Lock()
	afterClients := len(clients)
	clientsMutex.Unlock()

	if initialClients != afterClients {
		t.Error("Broadcast nuk duhet te ndryshoje numrin e klienteve")
	}
}

// Test per edge cases
func TestEdgeCases(t *testing.T) {
	// Test 1: Board plot por fituesi mbulohet nga IsDraw
	initBoard()
	boardMutex.Lock()
	// Mbush te gjitha pozicionet
	board[0][0] = "X"
	board[0][1] = "X"
	board[0][2] = "X" // Fitore per X
	board[1][0] = "O"
	board[1][1] = "O"
	board[1][2] = "X"
	board[2][0] = "X"
	board[2][1] = "O"
	board[2][2] = "O"
	boardMutex.Unlock()

	// CheckWin duhet te gjeje fituesi para se IsDraw te thirret
	winner := CheckWin()
	if winner != "X" {
		t.Error("CheckWin duhet te gjeje fituesi edhe kur board eshte plot")
	}

	// Test 2: Levizje ne te gjitha pozicionet dhe kontrollo per errors
	initBoard()
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			err := MakeMove(i, j, "X")
			if err != nil {
				t.Errorf("MakeMove(%d, %d) nuk duhej te jepte error ne pozicion bosh", i, j)
			}
			// Provo te vendosesh prap
			err = MakeMove(i, j, "O")
			if err == nil {
				t.Errorf("MakeMove(%d, %d) duhej te jepte error per pozicion te zene", i, j)
			}
		}
	}
}

// Test per BoardToString me pozicione te ndryshme
func TestBoardToStringVariations(t *testing.T) {
	testCases := []struct {
		name          string
		setup         func()
		shouldContain []string
	}{
		{
			name:          "Board bosh",
			setup:         func() { initBoard() },
			shouldContain: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"},
		},
		{
			name: "Board me X dhe O",
			setup: func() {
				initBoard()
				boardMutex.Lock()
				board[0][0] = "X"
				board[1][1] = "O"
				board[2][2] = "X"
				boardMutex.Unlock()
			},
			shouldContain: []string{"X", "O", "2", "3", "4"},
		},
		{
			name: "Board plot",
			setup: func() {
				initBoard()
				boardMutex.Lock()
				board[0][0] = "X"
				board[0][1] = "O"
				board[0][2] = "X"
				board[1][0] = "O"
				board[1][1] = "X"
				board[1][2] = "O"
				board[2][0] = "X"
				board[2][1] = "O"
				board[2][2] = "X"
				boardMutex.Unlock()
			},
			shouldContain: []string{"X", "O"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup()
			result := BoardToString()

			for _, substr := range tc.shouldContain {
				if !contains(result, substr) {
					t.Errorf("%s: BoardToString duhet te permbaje '%s'", tc.name, substr)
				}
			}
		})
	}
}

// Test per concurrent access (thread safety)
func TestConcurrentAccess(t *testing.T) {
	initBoard()

	// Testo qe multiple goroutines mund te lexojne board-in pa crash
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			CheckWin()
			IsDraw()
			BoardToString()
			done <- true
		}()
	}

	// Prit qe te gjitha goroutines te perfundojne
	for i := 0; i < 10; i++ {
		<-done
	}
}

// Test per simbole te ndryshem
func TestDifferentSymbols(t *testing.T) {
	initBoard()

	// Testo me X
	err := MakeMove(0, 0, "X")
	if err != nil {
		t.Error("MakeMove me 'X' duhej te funksiononte")
	}

	// Testo me O
	err = MakeMove(0, 1, "O")
	if err != nil {
		t.Error("MakeMove me 'O' duhej te funksiononte")
	}

	boardMutex.Lock()
	if board[0][0] != "X" || board[0][1] != "O" {
		t.Error("Simbolet nuk u vendosen sakte")
	}
	boardMutex.Unlock()
}

// Test per BoardToString
func TestBoardToString(t *testing.T) {
	initBoard()

	boardMutex.Lock()
	board[0][0] = "X"
	board[1][1] = "O"
	boardMutex.Unlock()

	result := BoardToString()

	// Kontrollo nese permban X dhe O
	if !contains(result, "X") {
		t.Error("BoardToString duhet te permbaje 'X'")
	}
	if !contains(result, "O") {
		t.Error("BoardToString duhet te permbaje 'O'")
	}
	// Kontrollo nese ka numra per pozicionet boshe
	if !contains(result, "2") {
		t.Error("BoardToString duhet te permbaje numra per pozicionet boshe")
	}
}

// Test per ResetGame
func TestResetGame(t *testing.T) {
	// Mbush board-in
	boardMutex.Lock()
	board[0][0] = "X"
	board[1][1] = "O"
	board[2][2] = "X"
	boardMutex.Unlock()

	turnMutex.Lock()
	currentTurn = "O"
	turnMutex.Unlock()

	symbolMutex.Lock()
	usedSymbols["X"] = true
	usedSymbols["O"] = true
	symbolMutex.Unlock()

	// Reset loja
	ResetGame()

	// Kontrollo nese board-i u fshi
	boardMutex.Lock()
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i][j] != " " {
				t.Errorf("Pas reset, board[%d][%d] duhet te jete bosh", i, j)
			}
		}
	}
	boardMutex.Unlock()

	// Kontrollo nese rradha u kthye ne X
	turnMutex.Lock()
	if currentTurn != "X" {
		t.Errorf("Pas reset, currentTurn duhet te jete 'X', por eshte '%s'", currentTurn)
	}
	turnMutex.Unlock()

	// Kontrollo nese simbolet u fshin
	symbolMutex.Lock()
	if len(usedSymbols) != 0 {
		t.Errorf("Pas reset, usedSymbols duhet te jete bosh, por ka %d elemente", len(usedSymbols))
	}
	symbolMutex.Unlock()
}

// Test per scenarios te ndryshem levizjesh
func TestGameScenario(t *testing.T) {
	initBoard()

	// Skenari: X fiton me diagonale
	moves := []struct {
		row, col int
		player   string
	}{
		{0, 0, "X"}, // X
		{0, 1, "O"}, // O
		{1, 1, "X"}, // X
		{0, 2, "O"}, // O
		{2, 2, "X"}, // X fiton
	}

	for _, move := range moves {
		err := MakeMove(move.row, move.col, move.player)
		if err != nil {
			t.Errorf("Levizja (%d, %d) per lojtarin '%s' duhej te ishte e suksesshme",
				move.row, move.col, move.player)
		}
	}

	winner := CheckWin()
	if winner != "X" {
		t.Errorf("Ne kete skenare, fituesi duhet te jete 'X', por eshte '%s'", winner)
	}
}

// Helper function per te kontrolluar nese nje string permban nje substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

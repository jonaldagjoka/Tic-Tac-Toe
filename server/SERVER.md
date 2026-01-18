# SERVER PSEUDOCODE - Tic-Tac-Toe

## Strukturat e të dhënave globale
```
GLOBAL board[3][3]               // Tabela e lojës 3x3
GLOBAL usedSymbols               // Map për simbolet e përdorura (X ose O)
GLOBAL clients                   // Map për lidhjet e klientëve
GLOBAL currentTurn               // Rradha aktuale ("X" ose "O")
GLOBAL clientSymbols             // Map për simbolin e çdo klienti
GLOBAL mutex objects             // Për sinkronizim thread-safe:
    - boardMutex
    - symbolMutex
    - clientsMutex
    - turnMutex
    - clientSymbolsMutex
```

## Funksioni Kryesor (main)
```
PROCEDURE main()
    CALL initBoard()             // Inicializo tabelën 3x3 me hapësira
    
    port = ":8080"
    listener = LISTEN on TCP port 8080
    
    IF listener fails THEN
        PRINT "Error: " + error message
        RETURN
    END IF
    
    PRINT "Server started at port 8080"
    
    LOOP forever
        connection = ACCEPT new client connection
        
        IF connection fails THEN
            PRINT "Error in Accept: " + error message
            CONTINUE to next iteration
        END IF
        
        START new goroutine: handleClient(connection)
    END LOOP
END PROCEDURE
```

## Menaxhimi i Klientit (handleClient)
```
PROCEDURE handleClient(conn)
    player = ""
    
    // Cleanup kur funksioni mbaron
    DEFER:
        CLOSE connection
        
        LOCK clientsMutex
        REMOVE conn from clients map
        UNLOCK clientsMutex
        
        LOCK clientSymbolsMutex
        REMOVE conn from clientSymbols map
        UNLOCK clientSymbolsMutex
        
        LOCK symbolMutex
        REMOVE player from usedSymbols
        UNLOCK symbolMutex
        
        PRINT "Client disconnected: " + conn.RemoteAddr()
    
    // Regjistro klientin
    LOCK clientsMutex
    ADD conn to clients map
    UNLOCK clientsMutex
    
    PRINT "Client connected: " + conn.RemoteAddr()
    
    reader = CREATE buffered reader for conn
    
    // === FAZA 1: ZGJEDHJA E SIMBOLIT ===
    SEND "Choose your weapon (X or O):\n" to conn
    
    LOOP
        choice = READ line from reader
        
        IF read fails THEN
            RETURN
        END IF
        
        choice = TRIM and UPPERCASE choice
        
        IF choice is not "X" AND choice is not "O" THEN
            SEND "Invalid symbol, try again:\n" to conn
            CONTINUE
        END IF
        
        LOCK symbolMutex
        IF choice is already in usedSymbols THEN
            UNLOCK symbolMutex
            SEND "Symbol already taken, choose another:\n" to conn
            CONTINUE
        END IF
        
        SET usedSymbols[choice] = true
        UNLOCK symbolMutex
        
        player = choice
        
        LOCK clientSymbolsMutex
        SET clientSymbols[conn] = player
        UNLOCK clientSymbolsMutex
        
        SEND "You chose " + player + "\n" to conn
        BREAK loop
    END LOOP
    
    // === FAZA 2: SHFAQ BOARD-IN FILLESTAR ===
    SEND "\nCurrent board:\n" to conn
    SEND BoardToString() to conn
    SEND "Current turn: " + currentTurn + "\n\n" to conn
    
    // === FAZA 3: LOJA ===
    LOOP forever
        // Kontrollo rradhën
        LOCK turnMutex
        isMyTurn = (player == currentTurn)
        UNLOCK turnMutex
        
        IF isMyTurn THEN
            SEND "Enter your move (1-9):\n" to conn
        ELSE
            SEND "Waiting for opponent's move...\n" to conn
        END IF
        
        // Lexo lëvizjen
        msg = READ line from reader
        
        IF read fails THEN
            RETURN
        END IF
        
        msg = TRIM msg
        pos = CONVERT msg to integer
        
        IF conversion fails OR pos < 1 OR pos > 9 THEN
            SEND "Invalid input! Enter a number between 1 and 9\n" to conn
            CONTINUE
        END IF
        
        // Konverto pozicionin në koordinata
        row = (pos - 1) / 3
        col = (pos - 1) % 3
        
        // Kontrollo përsëri rradhën (double-check)
        LOCK turnMutex
        IF player != currentTurn THEN
            UNLOCK turnMutex
            SEND "Not your turn. Please wait.\n" to conn
            CONTINUE
        END IF
        UNLOCK turnMutex
        
        // Bëj lëvizjen
        error = CALL MakeMove(row, col, player)
        
        IF error exists THEN
            SEND "Cell already occupied, try again\n" to conn
            CONTINUE
        END IF
        
        // Ndrysho rradhën
        LOCK turnMutex
        IF currentTurn == "X" THEN
            currentTurn = "O"
        ELSE
            currentTurn = "X"
        END IF
        UNLOCK turnMutex
        
        // Broadcast update te të gjithë klientët
        CALL broadcast("\n--- Move made by " + player + " at position " + msg + " ---\n")
        CALL broadcast(BoardToString())
        CALL broadcast("Turn: " + currentTurn + "\n\n")
        
        // === KONTROLLO PËr FITORE ===
        winner = CALL CheckWin()
        
        IF winner != "" THEN
            CALL broadcast("\nPlayer " + winner + " wins!\n\n")
            
            LOCK clientsMutex
            LOCK clientSymbolsMutex
            
            FOR EACH client IN clients
                IF clientSymbols[client] != winner THEN
                    // Ky është humësi
                    SEND "\nYou lost! Disconnecting...\n" to client
                    CLOSE client
                    REMOVE client from clients map
                    REMOVE client from clientSymbols map
                    
                    LOCK symbolMutex
                    REMOVE clientSymbols[client] from usedSymbols
                    UNLOCK symbolMutex
                ELSE
                    // Ky është fituesi
                    SEND "\nCongratulations! Waiting for new opponent...\n" to client
                END IF
            END FOR
            
            UNLOCK clientSymbolsMutex
            UNLOCK clientsMutex
            
            CALL ResetGame()
            
            IF player == winner THEN
                SEND "Waiting for opponent to join...\n" to conn
                CONTINUE loop
            ELSE
                RETURN  // Humësi del nga funksioni
            END IF
        END IF
        
        // === KONTROLLO BARAZIMIN ===
        IF CALL IsDraw() THEN
            CALL broadcast("\nDraw! No winner.\n\n")
            CALL broadcast("Game ended in a draw. Disconnecting both players...\n")
            CALL ResetGame()
            RETURN
        END IF
    END LOOP
END PROCEDURE
```

## Funksionet Ndihmëse

### initBoard - Inicializo tabelën
```
PROCEDURE initBoard()
    LOCK boardMutex
    
    FOR i = 0 TO 2
        FOR j = 0 TO 2
            board[i][j] = " "
        END FOR
    END FOR
    
    UNLOCK boardMutex
END PROCEDURE
```

### PrintBoard - Printo tabelën në console
```
PROCEDURE PrintBoard()
    FOR i = 0 TO 2
        PRINT " " + board[i][0] + " | " + board[i][1] + " | " + board[i][2]
        
        IF i < 2 THEN
            PRINT "---+---+---"
        END IF
    END FOR
END PROCEDURE
```

### MakeMove - Bëj një lëvizje në tabelë
```
PROCEDURE MakeMove(row, col, player) RETURNS error
    LOCK boardMutex
    
    IF board[row][col] != " " THEN
        UNLOCK boardMutex
        RETURN error "Cell already occupied"
    END IF
    
    board[row][col] = player
    
    PRINT "\nBoard after move:"
    CALL PrintBoard()
    
    UNLOCK boardMutex
    RETURN nil (no error)
END PROCEDURE
```

### CheckWin - Kontrollo nëse ka fitues
```
PROCEDURE CheckWin() RETURNS winner_string
    LOCK boardMutex
    
    // Kontrollo rreshtat (rows)
    FOR i = 0 TO 2
        IF board[i][0] != " " AND 
           board[i][0] == board[i][1] AND 
           board[i][1] == board[i][2] THEN
            winner = board[i][0]
            UNLOCK boardMutex
            RETURN winner
        END IF
    END FOR
    
    // Kontrollo kolonat (columns)
    FOR i = 0 TO 2
        IF board[0][i] != " " AND 
           board[0][i] == board[1][i] AND 
           board[1][i] == board[2][i] THEN
            winner = board[0][i]
            UNLOCK boardMutex
            RETURN winner
        END IF
    END FOR
    
    // Kontrollo diagonalen kryesore (main diagonal)
    IF board[0][0] != " " AND 
       board[0][0] == board[1][1] AND 
       board[1][1] == board[2][2] THEN
        winner = board[0][0]
        UNLOCK boardMutex
        RETURN winner
    END IF
    
    // Kontrollo diagonalen dytësore (anti-diagonal)
    IF board[0][2] != " " AND 
       board[0][2] == board[1][1] AND 
       board[1][1] == board[2][0] THEN
        winner = board[0][2]
        UNLOCK boardMutex
        RETURN winner
    END IF
    
    UNLOCK boardMutex
    RETURN ""  // Nuk ka fitues
END PROCEDURE
```

### broadcast - Dërgo mesazh te të gjithë klientët
```
PROCEDURE broadcast(message)
    LOCK clientsMutex
    
    FOR EACH conn IN clients
        SEND message to conn
    END FOR
    
    UNLOCK clientsMutex
END PROCEDURE
```

### BoardToString - Konverto tabelën në string për shfaqje
```
PROCEDURE BoardToString() RETURNS string
    LOCK boardMutex
    
    result = CREATE empty string builder
    result.append("\n")
    
    // Krijo display board me numra për pozicionet bosh
    displayBoard = CREATE empty 3x3 array
    pos = 1
    
    FOR i = 0 TO 2
        FOR j = 0 TO 2
            IF board[i][j] == " " THEN
                displayBoard[i][j] = STRING(pos)
            ELSE
                displayBoard[i][j] = board[i][j]
            END IF
            pos = pos + 1
        END FOR
    END FOR
    
    // Formato board-in për shfaqje
    FOR i = 0 TO 2
        result.append(" ")
        result.append(displayBoard[i][0])
        result.append(" | ")
        result.append(displayBoard[i][1])
        result.append(" | ")
        result.append(displayBoard[i][2])
        result.append("\n")
        
        IF i < 2 THEN
            result.append("---+---+---\n")
        END IF
    END FOR
    
    result.append("\n")
    
    UNLOCK boardMutex
    RETURN result as string
END PROCEDURE
```

### IsDraw - Kontrollo nëse është barazim
```
PROCEDURE IsDraw() RETURNS boolean
    LOCK boardMutex
    
    FOR i = 0 TO 2
        FOR j = 0 TO 2
            IF board[i][j] == " " THEN
                UNLOCK boardMutex
                RETURN false  // Ka ende pozicione të lira
            END IF
        END FOR
    END FOR
    
    UNLOCK boardMutex
    RETURN true  // Tabela është plot, barazim
END PROCEDURE
```

### ResetGame - Reseto lojën
```
PROCEDURE ResetGame()
    // Reseto board-in
    LOCK boardMutex
    FOR i = 0 TO 2
        FOR j = 0 TO 2
            board[i][j] = " "
        END FOR
    END FOR
    UNLOCK boardMutex
    
    // Reseto rradhën
    LOCK turnMutex
    currentTurn = "X"
    UNLOCK turnMutex
    
    // Pastro simbolet e përdorura
    LOCK symbolMutex
    CLEAR usedSymbols map
    UNLOCK symbolMutex
    
    // Informo të gjithë klientët
    CALL broadcast("Game reset! Starting new game...\n")
    CALL broadcast(BoardToString())
    CALL broadcast("Turn: X\n\n")
END PROCEDURE
```

## RRJEDHA E SERVERIT (Flow)

```
1. Nis serverin në port 8080
2. Prit për lidhje nga klientët
3. Për çdo klient të ri (në goroutine të veçantë):
   
   A. REGJISTRIMI:
      ├─ Shto klientin në listë
      └─ Printo "Client connected"
   
   B. ZGJEDHJA E SIMBOLIT:
      ├─ Kërko zgjedhjen (X ose O)
      ├─ Valido input-in
      ├─ Kontrollo nëse simboli është i lirë
      └─ Regjistro simbolin e zgjedhur
   
   C. FILLIMI I LOJËS:
      ├─ Dërgo board-in fillestar
      └─ Shfaq rradhën aktuale
   
   D. LOOP I LOJËS (përgjithmonë):
      ├─ Kontrollo nëse është rradha e lojtarit
      ├─ Lexo lëvizjen (1-9)
      ├─ Valido input-in
      ├─ Valido rradhën përsëri
      ├─ Përditëso board-in
      ├─ Ndrysho rradhën
      ├─ Broadcast update te të gjithë
      ├─ Kontrollo fitoren:
      │  ├─ Nëse ka fitues:
      │  │  ├─ Deklaro fituesin
      │  │  ├─ Shkëput humësin
      │  │  ├─ Reseto lojën
      │  │  └─ Prit për kundërshtar të ri
      │  └─ Nëse është barazim:
      │     ├─ Deklaro barazim
      │     ├─ Reseto lojën
      │     └─ Shkëput të dy lojtarët
      └─ Përsërit
   
   E. CLEANUP (kur klienti shkëputet):
      ├─ Mbyll lidhjen
      ├─ Hiq nga lista e klientëve
      ├─ Pastro simbolin
      └─ Printo "Client disconnected"
```

## KONCEPTET KYÇE

### Thread Safety (Sinkronizimi)
- Përdoren **mutex** për të mbrojtur akseset konkurrente (kushi i garës)
- Çdo strukturë e përbashkët (board, clients, symbols) ka mutex-in e saj
- LOCK para leximit/shkrimit, UNLOCK pas përfundimit

### Goroutines (Procese Paralele)
- Çdo klient menaxhohet në goroutine të veçantë
- Serveri mund të menaxhojë shumë klientë njëkohësisht
- Komunikimi bëhet përmes lidhjes TCP

### Menaxhimi i Gabimeve
- Kontrolle në çdo hap kritik
- Cleanup automatik me DEFER
- Mesazhe informuese për përdoruesin
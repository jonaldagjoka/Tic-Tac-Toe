# CLIENT PSEUDOCODE - Tic-Tac-Toe

## Përshkrim i Përgjithshëm
Klienti është një program i thjeshtë që:
1. Lidhet me serverin
2. Lexon mesazhe nga serveri (në background)
3. Dërgon input nga përdoruesi te serveri

## Funksioni Kryesor (main)

```
PROCEDURE main()
    
    // === FAZA 1: LIDHJA ME SERVERIN ===
    conn = DIAL TCP to "192.168.135.34:8080"
    
    IF connection fails THEN
        PRINT "Error connecting to server: " + error message
        RETURN
    END IF
    
    DEFER CLOSE conn
    
    // Krijo lexues për të lexuar nga serveri dhe nga input-i
    reader = CREATE buffered reader for conn
    input = CREATE buffered reader for stdin (standard input)
    
    
    // === FAZA 2: GOROUTINE PËR TË LEXUAR NGA SERVERI ===
    START goroutine:
        LOOP forever
            // Lexo mesazhin nga serveri
            serverMsg = READ line from reader (terminated by '\n')
            
            IF read fails THEN
                PRINT "\nDisconnected from server"
                EXIT program (os.Exit(0))
            END IF
            
            // Pastro whitespace-in
            serverMsg = TRIM serverMsg
            
            // Shfaq mesazhin në ekran
            PRINT serverMsg
        END LOOP
    END goroutine
    
    
    // === FAZA 3: LOOP KRYESOR - DËRGO INPUT NGA PËRDORUESI ===
    LOOP forever
        // Shfaq promptin
        PRINT "> " (without newline)
        
        // Lexo input nga përdoruesi
        text = READ line from stdin
        
        IF read fails THEN
            PRINT "Error reading input: " + error message
            BREAK loop
        END IF
        
        // Pastro whitespace-in
        text = TRIM text
        
        // Dërgo input-in te serveri (shto '\n' në fund)
        numBytes = WRITE (text + "\n") to conn
        
        IF write fails THEN
            PRINT "Error sending to server: " + error message
            BREAK loop
        END IF
    END LOOP
    
END PROCEDURE
```

## RRJEDHA E KLIENTIT (Flow Diagram)

```
START
  │
  ├─> Lidhu me serverin (192.168.135.34:8080)
  │   │
  │   ├─ SUCCESS: Vazhdo
  │   └─ FAIL: Shfaq error dhe RETURN
  │
  ├─> Krijo dy procese paralele:
  │   │
  │   ├─────────────────────────────────────┐
  │   │                                     │
  │   │  GOROUTINE 1:                       │  MAIN THREAD:
  │   │  (Background Process)               │  (Input Loop)
  │   │                                     │
  │   │  LOOP përgjithmonë:                 │  LOOP përgjithmonë:
  │   │    ├─ Lexo nga serveri              │    ├─ Shfaq "> "
  │   │    ├─ Nëse gabim:                   │    ├─ Lexo input nga user
  │   │    │  ├─ Print "Disconnected"       │    ├─ Nëse gabim:
  │   │    │  └─ EXIT program               │    │  └─ BREAK loop
  │   │    ├─ TRIM mesazhin                 │    ├─ TRIM input
  │   │    └─ PRINT mesazhin                │    ├─ Dërgo te serveri
  │   │    └─ Përsërit                      │    ├─ Nëse gabim:
  │   │                                     │    │  └─ BREAK loop
  │   │                                     │    └─ Përsërit
  │   │                                     │
  │   └─────────────────────────────────────┘
  │
  └─> Përfundo (kur shkëputet)
```

## DETAJE TË FUNKSIONIMIT

### 1. Lidhja me Serverin
```
Action: net.Dial("tcp", "192.168.135.34:8080")
Purpose: Krijon një lidhje TCP me serverin
Result: 
  - Success: Merr një connection object
  - Failure: Shfaq error dhe programi mbaron
```

### 2. Leximi nga Serveri (Goroutine)
```
Running: Në background, parallel me main thread
Task: Pret vazhdimisht për mesazhe nga serveri
Behavior:
  - ReadString('\n'): Bllokon deri sa merr një linjë të plotë
  - Kur merr mesazh: E shfaq në console
  - Kur serveri shkëputet: Shfaq "Disconnected" dhe mbyll programin
  
Example Messages from Server:
  - "Choose your weapon (X or O):"
  - "Current board:"
  - "Enter your move (1-9):"
  - "Waiting for opponent's move..."
  - "Player X wins!"
```

### 3. Dërgimi i Input-it (Main Thread)
```
Running: Në main thread
Task: Lexon input nga përdoruesi dhe e dërgon te serveri
Behavior:
  - Print "> ": Shfaq promptin
  - ReadString('\n'): Pret që përdoruesi të shkruajë diçka
  - TRIM: Heq hapësirat e panevojshme
  - Write: Dërgon input-in te serveri (me '\n' në fund)
  
Example User Inputs:
  - "X" (zgjedhja e simbolit)
  - "5" (lëvizja në pozicionin 5)
  - "1" (lëvizja në pozicionin 1)
```

## KOMUNIKIMI ME SERVERIN

### Protokoli i Komunikimit

```
CLIENT → SERVER:
  Format: text + "\n"
  Examples:
    - "X\n"     (zgjedhja e simbolit)
    - "5\n"     (lëvizja)
    - "9\n"     (lëvizja)

SERVER → CLIENT:
  Format: text + "\n"
  Examples:
    - "Choose your weapon (X or O):\n"
    - "You chose X\n"
    - "Current board:\n"
    - " 1 | 2 | 3 \n"
    - "---+---+---\n"
    - " 4 | 5 | 6 \n"
    - "---+---+---\n"
    - " 7 | 8 | 9 \n"
    - "Enter your move (1-9):\n"
    - "Player X wins!\n"
```

## MENAXHIMI I GABIMEVE

### 1. Error në Lidhje
```
IF conn = DIAL fails THEN
    PRINT "Error connecting to server: [error]"
    RETURN (programi mbaron)
END IF
```

### 2. Error në Lexim nga Serveri
```
IF serverMsg = READ fails THEN
    PRINT "\nDisconnected from server"
    EXIT program (os.Exit(0))
END IF

Shkaqe të mundshme:
  - Serveri u mbyll
  - Lidhja u ndërpre
  - Timeout
```

### 3. Error në Lexim nga Input
```
IF text = READ from stdin fails THEN
    PRINT "Error reading input: [error]"
    BREAK loop (mbyll programin)
END IF

Shkaqe të mundshme:
  - EOF (End of File)
  - Input stream u mbyll
```

### 4. Error në Dërgim te Serveri
```
IF WRITE to conn fails THEN
    PRINT "Error sending to server: [error]"
    BREAK loop (mbyll programin)
END IF

Shkaqe të mundshme:
  - Serveri u shkëput
  - Lidhja u ndërpre
```

## SHEMBULL I INTERAKSIONIT

```
=== CLIENT SIDE (User View) ===

[Program nis]
Choose your weapon (X or O):
> X
You chose X

Current board:

 1 | 2 | 3 
---+---+---
 4 | 5 | 6 
---+---+---
 7 | 8 | 9 

Current turn: X

Enter your move (1-9):
> 5

--- Move made by X at position 5 ---

 1 | 2 | 3 
---+---+---
 4 | X | 6 
---+---+---
 7 | 8 | 9 

Turn: O

Waiting for opponent's move...

--- Move made by O at position 1 ---

 O | 2 | 3 
---+---+---
 4 | X | 6 
---+---+---
 7 | 8 | 9 

Turn: X

Enter your move (1-9):
> 3

[... loja vazhdon ...]

Player X wins!

Congratulations! Waiting for new opponent...
Waiting for opponent to join...
```

## KONCEPTET KYÇE

### 1. Goroutines (Concurrency)
```
Klienti përdor 2 thread paralele:
  1. Main Thread: Lexon input nga user dhe e dërgon
  2. Background Goroutine: Lexon mesazhe nga serveri
  
Përparësitë:
  - User mund të shohë mesazhe në kohë reale
  - Nuk bllokon kur pret për input
  - Komunikim i vazhdueshëm dy-drejtimësh
```

### 2. Buffered Reader
```
Purpose: Lexim efikas i të dhënave
Benefits:
  - ReadString('\n'): Lexon deri në newline
  - Optimizon leximin e network data
```

### 3. DEFER për Cleanup
```
DEFER CLOSE conn

Garanton që:
  - Lidhja mbyllet gjithmonë
  - Edhe nëse ka error, cleanup ekzekutohet
```

### 4. Simplicity
```
Klienti është shumë i thjeshtë:
  - Nuk ka logjikë të lojës
  - Nuk ruan state
  - Vetëm transmeton mesazhe
  
Të gjitha vendimet dhe logjika janë në server!
```
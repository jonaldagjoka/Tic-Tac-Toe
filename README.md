# Tic Tac Toe - Lojë Multiplayer me Go

Një implementim i plotë i lojës Tic Tac Toe (X dhe O) me arkitekturë klient-server, i shkruar në gjuhën programuese Go.

---

## Përmbajtja

- [Përshkrimi i Projektit](#përshkrimi-i-projektit)
- [Veçoritë Kryesore](#veçoritë-kryesore)
- [Arkitektura](#arkitektura)
- [Instalimi](#instalimi)
- [Si të Luash](#si-të-luash)
- [Struktura e Projektit](#struktura-e-projektit)
- [Detaje Teknike](#detaje-teknike)
- [Shembuj Përdorimi](#shembuj-përdorimi)

---

## Përshkrimi i Projektit

Ky projekt është një lojë Tic Tac Toe në kohë reale që funksionon mbi rrjet. Serveri menaxhon logjikën e lojës dhe komunikon me klientët përmes protokollit TCP. Çdo lojtar lidhet me serverin dhe luan kundër lojtarëve të tjerë të lidhur.

---

## Veçoritë Kryesore

- **Komunikim në Kohë Reale**: Përdor TCP sockets për shkëmbim të shpejtë mesazhesh
- **Shumë Lojtarë**: Serveri pranon lidhje nga shumë klientë njëkohësisht
- **Konkurrencë e Sigurt**: Përdor mutex për të shmangur gabimet në aksesimin paralel të të dhënave
- **Tabelë Dinamike**: Shfaq pozicionet e lira me numra (1-9) për lehtësi përdorimi
- **Menaxhim Automatik**: Loja rifiillon automatikisht pas çdo përfundimi
- **Zgjedhje Simboli**: Çdo lojtar zgjedh X ose O në fillim të lojës

---

## Arkitektura

Projekti përbëhet nga dy komponentë kryesorë:

### 1. **Serveri** (`server.go`)
- Dëgjon për lidhje të reja në portin `8080`
- Krijon një **goroutine** të veçantë për çdo klient
- Menaxhon gjendjen globale të lojës (tabela, radha, simbolet)
- Transmeton përditësimet tek të gjithë lojtarët
- Kontrollon kushtet e fitores dhe barazimit

### 2. **Klienti** (`client.go`)
- Lidhet me serverin përmes TCP
- Përdor dy **goroutines**:
  - Një për të lexuar mesazhet nga serveri
  - Një për të dërguar hyrjet e përdoruesit
- Shfaq tabelën dhe mesazhet në konsolë

---

## Instalimi

### Parakushtet
- **Go 1.16** ose më i ri i instaluar
- Lidhje në rrjet (lokal ose LAN)

### Hapat e Instalimit

1. **Klono ose shkarko projektin:**
   ```bash
   mkdir tic-tac-toe-game
   cd tic-tac-toe-game
   ```

2. **Krijo file-at e projektit:**
   - Kopjo kodin e `server.go`
   - Kopjo kodin e `client.go`

3. **Inicializo modulin Go:**
   ```bash
   go mod init tic-tac-toe
   ```

4. **Ndrysho IP adresën në `client.go` (rreshti 12):**
   ```go
   // Për testim lokal
   conn, err := net.Dial("tcp", "localhost:8080")
   
   // Për lidhje në rrjet lokal (LAN)
   conn, err := net.Dial("tcp", "192.168.X.X:8080")
   ```

---

##  Si të Luash

### Hapi 1: Fillo Serverin
Hap një terminal dhe ekzekuto:
```bash
go run server.go
```

Duhet të shfaqet:
```
Server started at port :8080
```

### Hapi 2: Fillo Lojtarin e Parë
Hap një terminal të ri dhe ekzekuto:
```bash
go run client.go
```

Zgjedh simbolin:
```
Choose your weapon (X or O):
> X
```

### Hapi 3: Fillo Lojtarin e Dytë
Hap një terminal të tretë dhe ekzekuto:
```bash
go run client.go
```

Zgjedh simbolin e mbetur:
```
Choose your weapon (X or O):
> O
```

### Hapi 4: Luaj
Çdo lojtar vendos numrin e pozicionit (1-9) kur është radha e tij:

```
 1 | 2 | 3 
---+---+---
 4 | 5 | 6 
---+---+---
 7 | 8 | 9 

Enter your move (1-9):
> 5
```

---

##  Struktura e Projektit

```
tic-tac-toe-game/
│
├── server.go          # Kodi i serverit
├── client.go          # Kodi i klientit
├── go.mod             # File i modulit Go
├── README.md          # Dokumentacionet
└── Tic_Tac_Toe.png    # Bllokskemat 
```

---

## Detaje Teknike

### Variablat Globale (Serveri)

| Variabla | Tipi | Përshkrimi |
|----------|------|------------|
| `board` | `[3][3]string` | Tabela 3x3 e lojës |
| `currentTurn` | `string` | Radha aktuale (X ose O) |
| `usedSymbols` | `map[string]bool` | Simbolet që janë në përdorim |
| `clients` | `map[net.Conn]bool` | Lista e klientëve të lidhur |
| `clientSymbols` | `map[net.Conn]string` | Simboli i çdo klienti |

### Mutex për Konkurrencë të Sigurt

- `boardMutex` - Mbron tabelën nga aksesi paralel
- `turnMutex` - Mbron variablën e radhës
- `symbolMutex` - Mbron simbolet e përdorura
- `clientsMutex` - Mbron listën e klientëve
- `clientSymbolsMutex` - Mbron hartën e simboleve

### Funksionet Kryesore (Serveri)

| Funksioni | Përshkrimi |
|-----------|------------|
| `main()` | Fillon serverin dhe pranon lidhje |
| `handleClient()` | Menaxhon komunikimin me një klient |
| `MakeMove()` | Vendos një simbol në tabelë |
| `CheckWin()` | Kontrollon nëse ka fitues |
| `IsDraw()` | Kontrollon nëse është barazim |
| `broadcast()` | Dërgon mesazh tek të gjithë klientët |
| `BoardToString()` | Konverton tabelën në string për shfaqje |
| `ResetGame()` | Rifiillon lojën pas përfundimit |

---

##  Shembuj Përdorimi

### Shembull i Një Loje të Plotë

**Terminal i Serverit:**
```
Server started at port :8080
Client connected: 192.168.1.100:54321
Client connected: 192.168.1.101:54322

Board after move:
   |   | X 
---+---+---
   |   |   
---+---+---
   |   |   

Board after move:
   |   | X 
---+---+---
   | O |   
---+---+---
   |   |   

...

Player X wins!
```

**Terminal i Lojtarit X:**
```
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
> 3

--- Move made by X at position 3 ---
 1 | 2 | X 
---+---+---
 4 | 5 | 6 
---+---+---
 7 | 8 | 9 

Turn: O

Waiting for opponent's move...
```

**Terminal i Lojtarit O:**
```
Choose your weapon (X or O):
> O
You chose O

Waiting for opponent's move...

--- Move made by X at position 3 ---
 1 | 2 | X 
---+---+---
 4 | 5 | 6 
---+---+---
 7 | 8 | 9 

Turn: O

Enter your move (1-9):
> 5
```

---

##  Logjika e Lojës

### Rrjedha e Lojës

1. **Lidhja**: Klienti lidhet me serverin
2. **Zgjedhja e Simbolit**: Klienti zgjedh X ose O
3. **Loja Fillon**: X luan i pari
4. **Radhët**: Lojtarët alternojnë derisa dikush fiton ose ndodh barazim
5. **Përfundimi**:
   - Nëse ka fitues: humbësi shkëputet, fituesi pret kundërshtar të ri
   - Nëse është barazim: të dy shkëputen dhe loja rifiillon

### Kushtet e Fitores

Një lojtar fiton nëse plotëson:
- Një rresht të plotë (horizontal)
- Një kolonë të plotë (vertikal)
- Një diagonale të plotë

### Barazimi

Loja është barazim kur:
- Tabela është plotësisht e mbushur
- Askush nuk ka fituar

---

##  Siguria dhe Konkurrenca

Projekti përdor **mutex (mutual exclusion)** për të parandaluar:
- Race conditions në aksesimin e tabelës
- Konflikte kur disa klientë shkruajnë njëkohësisht
- Probleme me menaxhimin e radhës

Çdo aksesim i variablave të ndarë bëhet brenda një **lock/unlock** bllogu për siguri maksimale.

---

##  Zgjidhja e Problemeve

### Problemi: "Error connecting to server"
**Zgjidhja**: Sigurohu që serveri është duke u ekzekutuar dhe IP adresa në `client.go` është e saktë.

### Problemi: "Symbol already taken"
**Zgjidhja**: Simboli që zgjodhe është në përdorim. Provo simbolin tjetër.

### Problemi: "Not your turn"
**Zgjidhja**: Prit që lojtari tjetër të bëjë lëvizjen e tij.

### Problemi: Serveri nuk pranon lidhje
**Zgjidhja**: Kontrollo firewall-in ose përjashto portin 8080.

---
### Referenca 

https://miigon.medium.com/lets-write-a-tic-tactoe-in-golang-9556ed24e893

https://www.reddit.com/r/golang/comments/1br1hsn/my_first_go_project_a_small_tic_tac_toe/

https://www.reddit.com/r/golang/comments/41yxds/tictactoe_multiplayer_gameserver_using/

https://www.reddit.com/r/golang/

https://www.programonaut.com/learn-how-to-build-a-multiplayer-tic-tac-toe-1/

https://medium.com/@dinesht.bits/tic-tac-toe-in-golang-b04a7f23ae89

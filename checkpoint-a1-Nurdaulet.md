## Checkpoint – week 2 practice, 18.12.2026

Nurdaulet, SE-2501. Reviewer: Sultonbek.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 0:52, 0 hint(s) – Wrong key.
- Change race: Employees in order – 3/3 tests in 0:33.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: Error: book X9 not found
- The least clear name, and why: Error: book X9 not found

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card              | Req. | Topic              | Result | My prediction | Did what A1 asks |
| ----------------- | ---- | ------------------ | ------ | ------------- | ---------------- |
| Which GetDetails? | C5   | Interfaces         | ✓      | –             | yes              |
| Remove one star   | B2   | Pointer receivers  | ✓      | –             | yes              |
| Lowercase it      | P1   | Packages and names | ✓      | –             | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                      | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                                                                          | ✓      |
| The exact error message when you borrow a book that does not exist.            | book %s not found — where %s is the book ID. Example: book B7 not found.                       | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit(), Withdraw() and GetBalance() use the pointer receiver (b *BankAccount).              | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | The loop uses reflect.TypeOf(figure).Name() to get the type name and fmt.Printf() to print it. | ✓      |
| Key type and value type of the map in Company.                                 | Key type: uint64. Value type: Employee (interface). The map is map[uint64]Employee.            | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)

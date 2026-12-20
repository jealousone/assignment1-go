# Decisions

## 1. Maps and slices

In `library/library.go`, `BorrowBook` uses a map to find a book by ID. With a slice, it might have to check every book. In `bank/bank.go`, a slice keeps transactions in order, but a map could show them in any order.

## 2. Pointer receiver

In `bank/bank.go`, `Deposit` uses a pointer to change the actual balance. Without the pointer, it only changes a copy. In a test without the pointer, the balance stayed at 0.00 after a deposit of 100.

## 3. Employees

In `company/company.go`, both employee types have a `GetDetails` method. When `ListEmployees` calls it, Go picks the right method for each employee. Aida's details show her monthly salary, and Arman's show his hourly rate and hours worked.

## 4. Book order

I would add a slice of book IDs to `Library` in `library/library.go`. `AddBook` would save each new ID at the end of the slice. `ListAvailableBooks` would follow that order and skip borrowed books.

## 5. Self-check

During the self-check, the library menu showed nothing when no books were available. Now `libraryMenu` in `main.go` prints "No books available." The message also appears when all books are borrowed.

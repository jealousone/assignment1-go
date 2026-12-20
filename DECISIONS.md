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

The bank rejected a deposit of 0 and a withdrawal of 120 from a balance of 100. In `shapes/shapes.go`, the name `p` was changed to `halfPerimeter` to make the formula easier to read. In `bank/bank.go`, I would move the checks for positive, finite amounts into one function called `validateAmount` so `Deposit` and `Withdraw` can share it.

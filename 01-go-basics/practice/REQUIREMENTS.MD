# Exercise: status checker

Write a program in `practice/main.go` that checks whether a web address returns the status code you expect. You'd use something like this after moving a route, to confirm that it still answers correctly.

It takes two arguments, the address and the expected code. Run it from `01-go-basics`:

    go run ./practice https://example.com 200

## What it should do

| Case | What it should do | Exit code |
|---|---|---|
| Status matches | Say it matched | 0 |
| Status is different | Show the expected and actual codes | 1 |
| Site doesn't exist | Print the error | 1 |
| An argument is missing | Explain how to use it | 1 |
| Expected code isn't a number, like `abc` | Print a clear message | 1 |

## Expected input and output

Input: two arguments, in this order.

1. The web address, such as `https://example.com`
2. The status code you expect, as a whole number, such as `200`

Each run prints one line. Every command below starts with `go run ./practice`.

| # | Arguments | Expected output | Exit code |
|---|---|---|---|
| 1 | `https://example.com 200` | `OK: https://example.com returned 200` | 0 |
| 2 | `https://example.com 404` | `MISMATCH: https://example.com expected 404, got 200` | 1 |
| 3 | `https://this-site-does-not-exist.test 200` | `ERROR: ` followed by Go's own error message | 1 |
| 4 | `https://example.com` | `USAGE: practice <url> <expected status>` | 1 |
| 5 | *(none)* | `USAGE: practice <url> <expected status>` | 1 |
| 6 | `https://example.com abc` | `ERROR: expected status must be a number, got "abc"` | 1 |

Check the exit code with `echo $?` straight after each run. When your program exits with 1, `go run` also prints its own `exit status 1` line. That's normal and not part of your output.

## The new part

Everything in `os.Args` is a string, but `StatusCode` is a number, and Go won't compare the two. Run `go doc strconv.Atoi` to see how to convert one, and look at what it returns.

## Rules

- Start from an empty file and keep everything in `main`.
- Don't look at your old code or use AI suggestions.
- `go doc` and compiler errors are fine.
- Only use public test sites. No company or customer systems, and no internal hostnames.

## Grading, out of 10

- **5 points:** one for each case in the table
- **2 points:** every error is checked before its result is used
- **1 point:** the response is closed in the right place
- **1 point:** it passes `go vet` and `gofmt`
- **1 point:** you can explain one choice you're asked about

8 or more means you're ready for Stage 2. Below that, work on whatever was weak.

Say `review` when you're done.

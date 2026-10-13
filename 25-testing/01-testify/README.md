# Testing

In this task, you need to test the function `strstr` in Go using **`testify/assert`**.

## Function Description

The implementation is available in [exercise_test.go](exercise_test.go), if needed.
Below we show some examples of the expected behaviors.

### `strstr(str string, substr string) int`

- Returns the **index of the first occurrence** of `substr` in `str`.
- Returns `0` if `substr` is empty.
- Returns `-1` if `substr` is not found.

**Example:**

```go
strstr("hello world", "lo")  // 3

strstr("hello", "Go")        // -1

strstr("abc", "")            // 0
```

## Requirements
1. Use only assert statements from the [testify/assert](https://pkg.go.dev/github.com/stretchr/testify/assert) package.
2. Do not modify the provided function signature.
3. Write exactly three test functions for the function `strstr`.

## Needed test functions:

- `StrStrMatch(t *testing.T)` — test when the substring exists
- `StrStrNoMatch(t *testing.T)` — test when the substring does not exist
- `StrStrEmptySubString(t *testing.T)` — test when the substring is empty

Insert the code into the file `exercise.go` at the placeholder `// INSERT YOUR CODE HERE`.

package ishiro

import (
	"golang.org/x/exp/constraints"
)

// Add function perform math addition operation
//
// For more information on the operation. Visit this article
// "[Addition]"
//
// It accepts two parameters of type Integer from "[Constraints]"
//   - a - Integer
//   - b - Integer
//
// [Addition]: https://www.mathsisfun.com/numbers/addition.html
// [Constraints]: https://pkg.go.dev/golang.org/x/exp/constraints
func Add[T constraints.Integer](a, b T) T {
	return a + b
}

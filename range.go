package go2linq

import (
	"iter"
	"math"

	"github.com/solsw/errorhelper"
)

// [Range] generates a sequence of [int]s within a specified range.
// It returns [ErrRangeOverflow] if the last value would exceed [math.MaxInt].
//
// [int]: https://pkg.go.dev/builtin#int
// [Range]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.range
func Range(start, count int) (iter.Seq[int], error) {
	if count < 0 {
		return nil, errorhelper.CallerError(ErrNegativeCount)
	}
	if count > 0 && start > math.MaxInt-(count-1) {
		return nil, errorhelper.CallerError(ErrRangeOverflow)
	}
	return func(yield func(int) bool) {
			for i := range count {
				if !yield(start + i) {
					return
				}
			}
		},
		nil
}

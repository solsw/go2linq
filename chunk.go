package go2linq

import (
	"iter"

	"github.com/solsw/errorhelper"
)

// [Chunk] splits the elements of a sequence into chunks of size at most 'size'.
//
// [Chunk]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.chunk
func Chunk[Source any](source iter.Seq[Source], size int) (iter.Seq[[]Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if size <= 0 {
		return nil, errorhelper.CallerError(ErrSizeOutOfRange)
	}
	return func(yield func([]Source) bool) {
			var chunk []Source
			for s := range source {
				chunk = append(chunk, s)
				if len(chunk) == size {
					if !yield(chunk) {
						return
					}
					chunk = nil
				}
			}
			if len(chunk) > 0 {
				yield(chunk)
			}
		},
		nil
}

package go2linq

import (
	"iter"

	"github.com/solsw/errorhelper"
	"github.com/solsw/generichelper"
)

// [DistinctBy] returns distinct elements from a sequence according to
// a specified key selector function and using [reflect.DeepEqual] to compare keys.
//
// [DistinctBy]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.distinctby
func DistinctBy[Source, Key any](source iter.Seq[Source], keySelector func(Source) Key) (iter.Seq[Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if keySelector == nil {
		return nil, errorhelper.CallerError(ErrNilSelector)
	}
	r, err := DistinctByEq(source, keySelector, generichelper.DeepEqual[Key])
	if err != nil {
		return nil, errorhelper.CallerError(err)
	}
	return r, nil
}

// [DistinctByEq] returns distinct elements from a sequence according to
// a specified key selector function and using a specified 'keyEqual' to compare keys.
//
// [DistinctByEq]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.distinctby
func DistinctByEq[Source, Key any](source iter.Seq[Source],
	keySelector func(Source) Key, keyEqual func(Key, Key) bool) (iter.Seq[Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if keySelector == nil {
		return nil, errorhelper.CallerError(ErrNilSelector)
	}
	if keyEqual == nil {
		return nil, errorhelper.CallerError(ErrNilEqual)
	}
	return distinctValues(distinctKeysEq(source, keySelector, keyEqual)), nil
}

func distinctKeysEq[Source, Key any](source iter.Seq[Source], keySelector func(Source) Key,
	equal func(Key, Key) bool) iter.Seq2[Source, Key] {
	return func(yield func(Source, Key) bool) {
		var seen []Key
		for s := range source {
			k := keySelector(s)
			if elInElelEq(k, seen, equal) {
				continue
			}
			seen = append(seen, k)
			if !yield(s, k) {
				return
			}
		}
	}
}

// [DistinctByCmp] returns distinct elements from a sequence according to a specified key selector function
// and using a specified 'compare' to compare keys. (See [DistinctCmp].)
//
// [DistinctByCmp]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.distinctby
func DistinctByCmp[Source, Key any](source iter.Seq[Source],
	keySelector func(Source) Key, compare func(Key, Key) int) (iter.Seq[Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if keySelector == nil {
		return nil, errorhelper.CallerError(ErrNilSelector)
	}
	if compare == nil {
		return nil, errorhelper.CallerError(ErrNilCompare)
	}
	return distinctValues(distinctKeysCmp(source, keySelector, compare)), nil
}

func distinctKeysCmp[Source, Key any](source iter.Seq[Source], keySelector func(Source) Key,
	compare func(Key, Key) int) iter.Seq2[Source, Key] {
	return func(yield func(Source, Key) bool) {
		var seen []Key
		for s := range source {
			k := keySelector(s)
			i := elIdxInElelCmp(k, seen, compare)
			if i < len(seen) && compare(k, seen[i]) == 0 {
				continue
			}
			elIntoElelAtIdx(k, &seen, i)
			if !yield(s, k) {
				return
			}
		}
	}
}

func distinctValues[Source, Key any](pairs iter.Seq2[Source, Key]) iter.Seq[Source] {
	return func(yield func(Source) bool) {
		for s := range pairs {
			if !yield(s) {
				return
			}
		}
	}
}

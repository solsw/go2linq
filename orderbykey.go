package go2linq

import (
	"cmp"
	"iter"
	"sort"

	"github.com/solsw/errorhelper"
)

func orderByKeyLsPrim[Source, Key any](source iter.Seq[Source],
	keySelector func(Source) Key, less func(Key, Key) bool) iter.Seq[Source] {
	type entry struct {
		value Source
		key   Key
	}
	return func(yield func(Source) bool) {
		var entries []entry
		for s := range source {
			entries = append(entries, entry{s, keySelector(s)})
		}
		sort.SliceStable(entries, func(i, j int) bool {
			return less(entries[i].key, entries[j].key)
		})
		for _, e := range entries {
			if !yield(e.value) {
				return
			}
		}
	}
}

// [OrderByKey] sorts the elements of a sequence in ascending order according to a key.
//
// [OrderByKey]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.orderby
func OrderByKey[Source any, Key cmp.Ordered](source iter.Seq[Source],
	keySelector func(Source) Key) (iter.Seq[Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if keySelector == nil {
		return nil, errorhelper.CallerError(ErrNilSelector)
	}
	return orderByKeyLsPrim(source, keySelector, cmp.Less), nil
}

// [OrderByKeyLs] sorts the elements of a sequence in ascending order of keys using a specified 'less' function.
//
// [OrderByKeyLs]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.orderby
func OrderByKeyLs[Source, Key any](source iter.Seq[Source],
	keySelector func(Source) Key, less func(Key, Key) bool) (iter.Seq[Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if keySelector == nil {
		return nil, errorhelper.CallerError(ErrNilSelector)
	}
	if less == nil {
		return nil, errorhelper.CallerError(ErrNilLess)
	}
	return orderByKeyLsPrim(source, keySelector, less), nil
}

// [OrderByKeyDesc] sorts the elements of a sequence in descending order according to a key.
//
// [OrderByKeyDesc]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.orderbydescending
func OrderByKeyDesc[Source any, Key cmp.Ordered](source iter.Seq[Source],
	keySelector func(Source) Key) (iter.Seq[Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if keySelector == nil {
		return nil, errorhelper.CallerError(ErrNilSelector)
	}
	return orderByKeyLsPrim(source, keySelector, ReverseLess[Key](cmp.Less)), nil
}

// [OrderByKeyDescLs] sorts the elements of a sequence in descending order of keys using a 'less' function.
//
// [OrderByKeyDescLs]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.orderbydescending
func OrderByKeyDescLs[Source, Key any](source iter.Seq[Source],
	keySelector func(Source) Key, less func(Key, Key) bool) (iter.Seq[Source], error) {
	if source == nil {
		return nil, errorhelper.CallerError(ErrNilSource)
	}
	if keySelector == nil {
		return nil, errorhelper.CallerError(ErrNilSelector)
	}
	if less == nil {
		return nil, errorhelper.CallerError(ErrNilLess)
	}
	return orderByKeyLsPrim(source, keySelector, ReverseLess(less)), nil
}

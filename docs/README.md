# go2linq
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/go2linq.svg)](https://pkg.go.dev/github.com/solsw/go2linq/v4)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/go2linq)

**go2linq** is a Go implementation of .NET's
[LINQ to Objects](https://learn.microsoft.com/dotnet/csharp/programming-guide/concepts/linq/linq-to-objects).
It brings the familiar LINQ query operators — `Where`, `Select`, `GroupBy`,
`Join`, `OrderBy`, `Aggregate` and dozens more — to Go, implemented as generic
functions over sequences.

See also:
[Language Integrated Query](https://en.wikipedia.org/wiki/Language_Integrated_Query),
[LINQ](https://learn.microsoft.com/dotnet/csharp/programming-guide/concepts/linq/),
[Enumerable Class](https://learn.microsoft.com/dotnet/api/system.linq.enumerable).

## Overview

**v4** of **go2linq** is built on Go's standard
[iterators](https://pkg.go.dev/iter#hdr-Iterators): a *sequence* is simply an
[`iter.Seq[T]`](https://pkg.go.dev/iter#Seq). Because operators consume and
produce plain `iter.Seq` values, go2linq composes naturally with the standard
library ([`slices`](https://pkg.go.dev/slices),
[`maps`](https://pkg.go.dev/maps)) and with any other code that speaks the
`iter.Seq` protocol — no custom collection type is required.

```go
package main

import (
	"fmt"

	"github.com/solsw/go2linq/v4"
	"github.com/solsw/iterhelper"
)

func main() {
	filter, _ := go2linq.Where(
		iterhelper.Var(1, 2, 3, 4, 5, 6, 7, 8),
		func(i int) bool { return i > 6 || i%2 == 0 },
	)
	squares, _ := go2linq.Select(
		filter,
		func(i int) string { return fmt.Sprintf("%d: %d", i, i*i) },
	)
	for square := range squares {
		fmt.Println(square)
	}
}
```

Output:

```
2: 4
4: 16
6: 36
7: 49
8: 64
```

## Installation

```
go get github.com/solsw/go2linq/v4
```

```go
import "github.com/solsw/go2linq/v4"
```

The v4 module requires **Go 1.27** or later.

## Design

### Argument and result errors

Most operators return `(result, error)` and validate their arguments when called.
For example, `SequenceEqual` and `SequenceEqualEq` return `ErrNilSource` for a
nil input sequence. With two valid sequences, a nil comparer passed to
`SequenceEqualEq` returns `ErrNilEqual`. Match these errors with `errors.Is`.

Some errors depend on the elements. For example, `Single` returns
`ErrMultipleElements` when it reads a second value. A deferred `Cast` uses a Go
type assertion and panics during iteration if an element has an incompatible type.

### Deferred vs. immediate execution

Deferred operators read their source when you iterate. Reusing a query over a
repeatable source runs it again and can reflect changes made between iterations.

| Operators | When results become available |
|-----------|-------------------------------|
| `Where`, `Select`, `Concat` | Yield as qualifying elements become available. Breaking the loop stops the upstream iteration. |
| `SkipLast(source, n)` | For positive `n`, buffers up to `n` elements and yields the first on read `n + 1`. This also works on infinite sources. |
| `TakeLast(source, n)` | For positive `n`, retains up to the last `n` elements and yields them in source order once the source ends. |
| `OrderBy`, `OrderByKey`, `GroupBy`, `CountBy`, `AggregateBy` and their variants | Read the entire source before yielding the first result on each iteration. |

Immediate operators such as `Count`, `First`, `Aggregate`, `SequenceEqual`,
`ToMap`, and `ToLookup` read input during the call. `First` can return as soon
as it reads one element.

### Naming conventions

go2linq exposes a base operator plus suffixed variants. The suffixes signal what
extra argument the variant takes:

| Suffix  | Meaning                                                              | Example                       |
|---------|---------------------------------------------------------------------|-------------------------------|
| `Idx`   | the element's index is passed to the predicate/selector             | `WhereIdx`, `SelectIdx`       |
| `Pred`  | takes a predicate to filter which elements qualify                  | `FirstPred`, `CountPred`      |
| `Sel`   | takes a selector that projects each element                         | `AverageSel`, `MaxSel`        |
| `By`    | groups/compares elements by a key selector                          | `DistinctBy`, `ExceptBy`      |
| `Res`   | takes a result selector to shape the output                         | `GroupByRes`                  |
| `Eq`    | takes an equality function `func(T, T) bool`                         | `DistinctEq`, `ContainsEq`    |
| `Cmp`   | takes a comparison function `func(T, T) int`                         | `DistinctCmp`, `UnionCmp`     |
| `Ls`    | takes a "less" function `func(T, T) bool`                            | `OrderByLs`, `MaxLs`          |
| `Def`   | takes an explicit default value                                     | `DefaultIfEmptyDef`           |

Equality-based operators such as `Distinct`, `Contains`, `SequenceEqual`, and
`GroupBy` use `reflect.DeepEqual` by default, so elements or keys can be slices.
The default ordering operators use `cmp.Less` on ordered types.
`ToMap` and `ToMapSel` use Go map-key equality and require comparable keys.

## Operators

### Filtering
`Where`, `WhereIdx`, `OfType`, `Cast`

### Projection
`Select`, `SelectIdx`, `SelectMany`, `SelectManyIdx`, `SelectManyColl`,
`SelectManyCollIdx`, `Zip`

### Partitioning
`Skip`, `SkipLast`, `SkipWhile`, `SkipWhileIdx`,
`Take`, `TakeLast`, `TakeWhile`, `TakeWhileIdx`, `Chunk`

`Chunk(source, size)` grows each chunk as elements arrive. It yields a final
partial chunk if needed. For example, a size of 100 on a three-element source
produces one slice containing those three elements.

### Concatenation
`Concat`, `ConcatMany`, `Append`, `Prepend`

### Ordering
`OrderBy`, `OrderByLs`, `OrderByDesc`, `OrderByDescLs`,
`OrderByKey`, `OrderByKeyLs`, `OrderByKeyDesc`, `OrderByKeyDescLs`,
`ThenLess`, `Reverse`, `ReverseLess`

### Grouping
`GroupBy`, `GroupByEq`, `GroupBySel`, `GroupBySelEq`,
`GroupByRes`, `GroupByResEq`, `GroupBySelRes`, `GroupBySelResEq`

### Joining
`Join`, `JoinEq`, `GroupJoin`, `GroupJoinEq`

### Set operations
`Distinct`, `DistinctCmp`, `DistinctEq`, `DistinctBy`, `DistinctByCmp`, `DistinctByEq`,
`Except`, `ExceptCmp`, `ExceptEq`, `ExceptBy`, `ExceptByCmp`, `ExceptByEq`,
`Intersect`, `IntersectCmp`, `IntersectEq`, `IntersectBy`, `IntersectByCmp`, `IntersectByEq`,
`Union`, `UnionCmp`, `UnionEq`, `UnionBy`, `UnionByCmp`, `UnionByEq`

`IntersectBy` and `ExceptBy` take elements from the first sequence and keys
from the second. Each calls the key selector once per element it reads from
the first sequence and yields at most one element per key, in first-sequence
order. The same rules apply to the `Eq` and `Cmp` variants.

### Aggregation
`Aggregate`, `AggregateSeed`, `AggregateSeedSel`,
`AggregateBy`, `AggregateByEq`, `AggregateBySel`, `AggregateBySelEq`,
`Average`, `AverageSel`, `Sum`, `SumSel`,
`Count`, `CountPred`, `CountBy`, `CountByEq`,
`Max`, `MaxLs`, `MaxSel`, `MaxSelLs`, `MaxBySel`, `MaxBySelLs`,
`Min`, `MinLs`, `MinSel`, `MinSelLs`, `MinBySel`, `MinBySelLs`

`Average` and `AverageSel` return a `float64`. For integer inputs or integer
selector results, they compute the mean exactly and round only the final
result. Two `int8` values of 100 therefore average to 100. For floating-point
values, both operators sum in `float64`. An empty source returns `ErrEmptySource`.

### Quantifiers
`All`, `Any`, `AnyPred`, `Contains`, `ContainsEq`, `SequenceEqual`, `SequenceEqualEq`

### Element operators
`First`, `FirstPred`, `FirstOrDefault`, `FirstOrDefaultPred`,
`Last`, `LastPred`, `LastOrDefault`, `LastOrDefaultPred`,
`Single`, `SinglePred`, `SingleOrDefault`, `SingleOrDefaultPred`,
`SingleOrZero`, `SingleOrZeroPred`,
`ElementAt`, `ElementAtOrDefault`, `DefaultIfEmpty`, `DefaultIfEmptyDef`

### Generation
`Empty`, `Range`, `Repeat`, `InfiniteSequence`

### Conversion & output
`ToMap`, `ToMapSel`,
`ToLookup`, `ToLookupEq`, `ToLookupSel`, `ToLookupSelEq`,
`Index`, `ApplyResultSelector`

`Lookup.EqualTo` compares groups in insertion order. The two lookups must have
the same number of groups, both key comparers must agree on each corresponding
pair of keys, and each group's values must be deeply equal in order.
A nil `Lookup.KeyEqual` uses `reflect.DeepEqual`.

### Helpers
`Identity` — selector that returns its argument unchanged.

For full signatures and per-operator documentation, see the
[Go Reference](https://pkg.go.dev/github.com/solsw/go2linq/v4).

## Errors

Use `errors.Is` to match these exported errors.

| Error                 | Meaning                                                    |
|-----------------------|------------------------------------------------------------|
| `ErrNilSource`        | the source sequence is `nil`                               |
| `ErrNilPredicate`     | a required predicate function is `nil`                     |
| `ErrNilSelector`      | a required selector function is `nil`                      |
| `ErrNilAccumulator`   | a required accumulator function is `nil`                   |
| `ErrNilEqual`         | a required equality function is `nil`                      |
| `ErrNilCompare`       | a required comparison function is `nil`                    |
| `ErrNilLess`          | a required "less" function is `nil`                        |
| `ErrNilNext`          | a required "next" function is `nil`                        |
| `ErrEmptySource`      | the source is empty where a value is required              |
| `ErrMultipleElements` | `Single` found more than one element                       |
| `ErrMultipleMatch`    | `SinglePred` matched more than one element                 |
| `ErrNoMatch`          | a predicate matched no element                             |
| `ErrIndexOutOfRange`  | the requested index is out of range                        |
| `ErrNegativeCount`    | `Range` or `Repeat` received a negative count                |
| `ErrRangeOverflow`    | the last value requested from `Range` exceeds `math.MaxInt` |
| `ErrSizeOutOfRange`   | a size argument (e.g. `Chunk`) is out of range             |
| `ErrDuplicateKeys`    | `ToMap` encountered duplicate keys                         |

## Examples

Runnable examples accompany every operator as `Example...` functions in the test
files; they are rendered in the
[package documentation](https://pkg.go.dev/github.com/solsw/go2linq/v4#pkg-examples).

## License

**go2linq** is distributed under the terms of the [LICENSE](https://github.com/solsw/go2linq?tab=MIT-1-ov-file#MIT-1-ov-file) file in the repository root.

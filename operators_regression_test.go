package go2linq

import (
	"cmp"
	"errors"
	"iter"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/solsw/iterhelper"
)

func TestAverageIntegerOverflow(t *testing.T) {
	type small int8
	got, err := Average(iterhelper.Var(small(100), small(100)))
	if got != 100 || err != nil {
		t.Errorf("Average = %v, %v; want 100", got, err)
	}
	got, err = AverageSel(iterhelper.Var(int64(math.MaxInt64), int64(math.MinInt64)), Identity[int64])
	if got != -0.5 || err != nil {
		t.Errorf("AverageSel = %v, %v; want -0.5", got, err)
	}
	got, err = Average(iterhelper.Var(uint64(math.MaxUint64), uint64(math.MaxUint64)))
	if got != float64(math.MaxUint64) || err != nil {
		t.Errorf("unsigned average = %v, %v; want %v", got, err, float64(math.MaxUint64))
	}
}

func TestRangeOverflow(t *testing.T) {
	if seq, err := Range(math.MaxInt, 2); !errors.Is(err, ErrRangeOverflow) || seq != nil {
		t.Fatal("Range(MaxInt, 2) should reject the unrepresentable last element")
	}
	seq, err := Range(math.MaxInt-1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if last, err := Last(seq); last != math.MaxInt || err != nil {
		t.Fatalf("last = %v, %v; want MaxInt", last, err)
	}
}

func TestSequenceEqualArgumentErrors(t *testing.T) {
	source := Empty[int]()
	_, err := SequenceEqual[int](nil, source)
	if !errors.Is(err, ErrNilSource) {
		t.Errorf("nil first source: got %v, want ErrNilSource", err)
	}
	_, err = SequenceEqualEq(source, nil, func(a, b int) bool { return a == b })
	if !errors.Is(err, ErrNilSource) {
		t.Errorf("nil second source: got %v, want ErrNilSource", err)
	}
	_, err = SequenceEqualEq(source, source, nil)
	if !errors.Is(err, ErrNilEqual) {
		t.Errorf("nil comparer: got %v, want ErrNilEqual", err)
	}
}

func TestChunkLargeSizeShortSource(t *testing.T) {
	chunks, err := Chunk(iterhelper.Var(7), math.MaxInt)
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Collect(chunks)
	if len(got) != 1 || !slices.Equal(got[0], []int{7}) {
		t.Fatalf("chunks = %v, want [[7]]", got)
	}
}

func TestLookupEqualityWithDifferentComparers(t *testing.T) {
	folded := &Lookup[string, int]{KeyEqual: strings.EqualFold}
	folded.Add("A", 1)
	strict := &Lookup[string, int]{KeyEqual: func(a, b string) bool { return a == b }}
	strict.Add("a", 1)
	var defaultLookup Lookup[string, int]
	defaultLookup.Add("a", 1)
	if !strict.EqualTo(&defaultLookup) || !defaultLookup.EqualTo(strict) {
		t.Error("a lookup with the default comparer should match identical keys and values")
	}
	if folded.EqualTo(strict) || strict.EqualTo(folded) {
		t.Error("both lookups must agree their keys are equal")
	}
	alsoFolded := &Lookup[string, int]{KeyEqual: strings.EqualFold}
	alsoFolded.Add("a", 1)
	if !folded.EqualTo(alsoFolded) || !alsoFolded.EqualTo(folded) {
		t.Error("both case-insensitive lookups should compare equal")
	}
}

func TestDeferredEnumeration(t *testing.T) {
	tests := []struct {
		name  string
		build func(iter.Seq[int]) (iter.Seq[int], error)
	}{
		{"OrderBy", OrderBy[int]},
		{"OrderByKey", func(s iter.Seq[int]) (iter.Seq[int], error) { return OrderByKey(s, Identity[int]) }},
		{"GroupBy", func(s iter.Seq[int]) (iter.Seq[int], error) {
			return GroupByRes(s, Identity[int], func(k int, _ iter.Seq[int]) int { return k })
		}},
		{"TakeLast", func(s iter.Seq[int]) (iter.Seq[int], error) { return TakeLast(s, 1) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reads := 0
			value := 0
			query, err := tc.build(func(yield func(int) bool) {
				reads++
				yield(value)
			})
			if err != nil || reads != 0 {
				t.Fatalf("construction read the source %d times, error %v", reads, err)
			}
			for _, next := range []int{3, 5} {
				value = next
				if got := slices.Collect(query); !slices.Equal(got, []int{value}) {
					t.Errorf("got %v, want [%d]", got, value)
				}
			}
		})
	}
}

func TestSkipLastStopsWithConsumer(t *testing.T) {
	reads := 0
	result, err := SkipLast(func(yield func(int) bool) {
		for i := range 10 {
			reads++
			if !yield(i) {
				return
			}
		}
	}, 2)
	if err != nil || reads != 0 {
		t.Fatalf("construction read %d elements, error %v", reads, err)
	}
	for range 2 {
		reads = 0
		if first, err := First(result); err != nil || first != 0 || reads != 3 {
			t.Errorf("First = %d, %v after %d reads; want 0 after 3", first, err, reads)
		}
	}
}

func TestSetOperatorsSelectKeyOnce(t *testing.T) {
	type operator func(iter.Seq[string], iter.Seq[int], func(string) int) (iter.Seq[string], error)
	tests := []struct {
		name  string
		build operator
		want  []string
	}{
		{"IntersectBy", IntersectBy[string, int], []string{"a"}},
		{"ExceptBy", ExceptBy[string, int], []string{"b"}},
		{"IntersectByCmp", func(s iter.Seq[string], keys iter.Seq[int], key func(string) int) (iter.Seq[string], error) {
			return IntersectByCmp(s, keys, key, cmp.Compare[int])
		}, []string{"a"}},
		{"ExceptByCmp", func(s iter.Seq[string], keys iter.Seq[int], key func(string) int) (iter.Seq[string], error) {
			return ExceptByCmp(s, keys, key, cmp.Compare[int])
		}, []string{"b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			result, err := tc.build(iterhelper.Var("a", "b"), iterhelper.Var(1), func(string) int {
				calls++
				return calls
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Collect(result); calls != 2 || !slices.Equal(got, tc.want) {
				t.Errorf("got %v after %d selector calls, want %v after 2", got, calls, tc.want)
			}
		})
	}
}

package go2linq

import (
	"iter"
	"math/big"
	"reflect"

	"github.com/solsw/errorhelper"
	"golang.org/x/exp/constraints"
)

func sumPrim[Source any, Result constraints.Integer | constraints.Float](source iter.Seq[Source],
	selector func(Source) Result) (Result, int) {
	var sum Result = 0
	count := 0
	for s := range source {
		sum += selector(s)
		count++
	}
	return sum, count
}

// [Sum] computes the sum of a sequence of [constraints.Integer] or [constraints.Float] values.
//
// [Sum]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.sum
func Sum[Source constraints.Integer | constraints.Float](source iter.Seq[Source]) (Source, error) {
	if source == nil {
		return 0, errorhelper.CallerError(ErrNilSource)
	}
	r, err := SumSel(source, Identity[Source])
	if err != nil {
		return 0, errorhelper.CallerError(err)
	}
	return r, nil
}

// [SumSel] computes the sum of a sequence of [constraints.Integer] or [constraints.Float] values
// that are obtained by invoking a transform function on each element of the input sequence.
//
// [SumSel]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.sum
func SumSel[Source any, Result constraints.Integer | constraints.Float](source iter.Seq[Source],
	selector func(Source) Result) (Result, error) {
	if source == nil {
		return 0, errorhelper.CallerError(ErrNilSource)
	}
	if selector == nil {
		return 0, errorhelper.CallerError(ErrNilSelector)
	}
	r, _ := sumPrim(source, selector)
	return r, nil
}

// [Average] computes the average of a sequence of [constraints.Integer] or [constraints.Float] values.
// Integer averages are rounded to float64 after division. Floating-point values are summed in float64.
//
// [Average]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.average
func Average[Source constraints.Integer | constraints.Float](source iter.Seq[Source]) (float64, error) {
	if source == nil {
		return 0, errorhelper.CallerError(ErrNilSource)
	}
	r, err := AverageSel(source, Identity[Source])
	if err != nil {
		return 0, errorhelper.CallerError(err)
	}
	return r, nil
}

// [AverageSel] computes the average of a sequence of [constraints.Integer] or [constraints.Float]
// values that are obtained by invoking a transform function on each element of the input sequence.
//
// [AverageSel]: https://learn.microsoft.com/dotnet/api/system.linq.enumerable.average
func AverageSel[Source any, Result constraints.Integer | constraints.Float](source iter.Seq[Source],
	selector func(Source) Result) (float64, error) {
	if source == nil {
		return 0, errorhelper.CallerError(ErrNilSource)
	}
	if selector == nil {
		return 0, errorhelper.CallerError(ErrNilSelector)
	}
	switch reflect.TypeFor[Result]().Kind() {
	case reflect.Float32, reflect.Float64:
		sum, count := sumPrim(source, func(s Source) float64 { return float64(selector(s)) })
		if count == 0 {
			return 0, errorhelper.CallerError(ErrEmptySource)
		}
		return sum / float64(count), nil
	}

	// Keep the integer sum exact even when it exceeds the selector's type.
	var sum, term big.Int
	var count uint64
	for s := range source {
		value := selector(s)
		if value < 0 {
			term.SetInt64(int64(value))
		} else {
			term.SetUint64(uint64(value))
		}
		sum.Add(&sum, &term)
		count++
	}
	if count == 0 {
		return 0, errorhelper.CallerError(ErrEmptySource)
	}
	mean, _ := new(big.Rat).SetFrac(&sum, term.SetUint64(count)).Float64()
	return mean, nil
}

package dwgo

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
)

func (e *evaluator) orderBy(input []value, callback func([]value) (value, error)) (value, error) {
	type sortKey struct {
		index  int
		number *big.Rat
		text   string
	}
	if err := e.allocate(len(input), evalValueBytes+32); err != nil {
		return value{}, err
	}
	keys := make([]sortKey, len(input))
	var numeric bool
	for i, item := range input {
		criterion, err := callback([]value{item, evalInteger(int64(i))})
		if err != nil {
			return value{}, err
		}
		criterion = evalKeyAsString(criterion)
		isNumber := evalIsNumber(criterion)
		if !isNumber && criterion.kind != "string" {
			return value{}, fmt.Errorf("orderBy criteria must return a Number or String")
		}
		if i == 0 {
			numeric = isNumber
		} else if numeric != isNumber {
			return value{}, fmt.Errorf("orderBy criteria must return keys of the same type")
		}
		key := sortKey{index: i, text: criterion.text}
		if numeric {
			key.number, err = evalNumber(criterion)
			if err != nil {
				return value{}, err
			}
			words := len(key.number.Num().Bits()) + len(key.number.Denom().Bits())
			if err := e.allocate(1, 64+8*words); err != nil {
				return value{}, err
			}
		}
		keys[i] = key
	}
	slices.SortStableFunc(keys, func(left, right sortKey) int {
		if numeric {
			return left.number.Cmp(right.number)
		}
		return strings.Compare(left.text, right.text)
	})
	items := make([]value, len(input))
	for i, key := range keys {
		items[i] = input[key.index]
	}
	return value{kind: "list", items: items}, nil
}

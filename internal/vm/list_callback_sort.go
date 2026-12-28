package vm

import "fmt"

// The callback can change either the size or the backing array of the list.
// Read the current contents again after each call into Apex.
type listCompare func(Value, Value) (int64, error)

func listCallbackIndexError(index, size int) error {
	return &RuntimeError{Type: "System.UnexpectedException", Message: fmt.Sprintf("Index %d out of bounds for length %d", index, size)}
}

func (compare listCompare) at(list *Coll, i, j int) (int64, error) {
	items := list.GetList()
	if i >= len(items) {
		return 0, listCallbackIndexError(i, len(items))
	}
	if j >= len(items) {
		return 0, listCallbackIndexError(j, len(items))
	}
	return compare(items[i], items[j])
}

// sort_that_changes_the_list/org.tsv: the small runs use adjacent comparisons.
// Each split exchanges the working copy and the list visible to Apex.
func (compare listCompare) sort(src, dst *Coll, lo, hi int) error {
	if hi-lo < 7 {
		for i := lo + 1; i < hi; i++ {
			for j := i; j > lo; j-- {
				order, err := compare.at(dst, j-1, j)
				if err != nil {
					return err
				}
				if order <= 0 {
					break
				}
				items := dst.GetList()
				if j >= len(items) {
					return listCallbackIndexError(max(j-1, len(items)), len(items))
				}
				items[j-1], items[j] = items[j], items[j-1]
			}
		}
		return nil
	}
	mid := lo + (hi-lo)/2
	if err := compare.sort(dst, src, lo, mid); err != nil {
		return err
	}
	if err := compare.sort(dst, src, mid, hi); err != nil {
		return err
	}
	order, err := compare.at(src, mid-1, mid)
	if err != nil {
		return err
	}
	left, right := lo, mid
	for out := lo; out < hi; out++ {
		takeLeft := left < mid
		if order > 0 && takeLeft && right < hi {
			cmp, err := compare.at(src, left, right)
			if err != nil {
				return err
			}
			takeLeft = cmp <= 0
		}
		var from int
		if takeLeft {
			from = left
			left++
		} else {
			from = right
			right++
		}
		in, dest := src.GetList(), dst.GetList()
		if from >= len(in) {
			return listCallbackIndexError(from, len(in))
		}
		if out >= len(dest) {
			return listCallbackIndexError(out, len(dest))
		}
		dest[out] = in[from]
	}
	return nil
}

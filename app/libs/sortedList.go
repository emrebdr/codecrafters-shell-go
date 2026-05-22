package libs

import "sort"

type SortedList struct {
	values []int
}

func NewSortedList() *SortedList {
	return &SortedList{
		values: []int{},
	}
}

func (s *SortedList) Add(items ...int) {
	s.values = append(s.values, items...)
	sort.Ints(s.values)
}

func (s *SortedList) PopItem() int {
	value := s.values[0]
	s.values = s.values[1:]

	return value
}

package calculator

type Stack[T any] struct {
	data []T
}

func (s *Stack[T]) Push(value T) {
	s.data = append(s.data, value)
}

func (s *Stack[T]) Pop() T {
	n := len(s.data)
	value := s.data[n-1]
	s.data = s.data[:n-1]

	return value
}

func (s *Stack[T]) Top() T {
	n := len(s.data)
	value := s.data[n-1]

	return value
}

func (s *Stack[T]) Empty() bool {
	n := len(s.data)
	return n == 0
}

func (s *Stack[T]) Len() int {
	return len(s.data)
}

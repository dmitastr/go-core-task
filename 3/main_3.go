package main

type StringIntMap struct {
	m map[string]int
}

func newStringIntMap() *StringIntMap {
	return &StringIntMap{make(map[string]int)}
}

func (s *StringIntMap) Add(k string, v int) {
	s.m[k] = v
}

func (s *StringIntMap) Get(k string) (int, bool) {
	v, ok := s.m[k]
	return v, ok
}

func (s *StringIntMap) Remove(k string) {
	delete(s.m, k)
}

func (s *StringIntMap) Exists(k string) bool {
	_, ok := s.Get(k)
	return ok
}

func (s *StringIntMap) Copy() *StringIntMap {
	s2 := newStringIntMap()
	for k, v := range s.m {
		s2.Add(k, v)
	}
	return s2
}

package main

func sliceIntersection(a, b []int) (bool, []int) {
	m := make(map[int]struct{})
	for _, v := range a {
		m[v] = struct{}{}
	}

	result := make([]int, 0)
	for _, v := range b {
		if _, ok := m[v]; ok {
			result = append(result, v)
		}
	}

	return len(result) != 0, result
}

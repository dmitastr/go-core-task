package main

func sliceDifference(a, b []string) []string {
	m := make(map[string]struct{})
	for _, v := range b {
		m[v] = struct{}{}
	}

	diff := make([]string, 0)
	for _, v := range a {
		if _, ok := m[v]; !ok {
			diff = append(diff, v)
		}
	}
	return diff
}

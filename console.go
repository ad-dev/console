package console

// experimental
func StringWidth(s string) int {
	w := 1
	p := 0
	len := 0
	for c := range s {
		w = 1
		if c > 0 && (c-p)%2 == 0 {
			w = (c - p) / 2
		}
		p = c
		len += w
	}
	return len
}

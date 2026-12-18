package table

import (
	"strings"
)

func (vt *ValueChange) isDifferent(cv0, cv1 string) bool {
	s0, s0ok := vt.V0.(string)
	s1, s1ok := vt.V1.(string)
	if cv0 != cv1 && (((strings.TrimSpace(cv0) == s0 && s0ok) || vt.V0 == nil) && ((strings.TrimSpace(cv1) == s1 && s1ok) || vt.V1 == nil)) {
		return true
	}
	return false
}

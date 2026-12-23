package netinfo

import "testing"

func TestFields(t *testing.T) {
	if len(Fields("a  b\tc")) != 3 {
		t.Fatal("bad fields")
	}
}

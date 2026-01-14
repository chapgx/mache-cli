package mache

import (
	"fmt"
	"testing"
)

func TestParse(t *testing.T) {
	s, e := ParseServer("http://127.0.0.1:4545/lib/stuff")
	if e != nil {
		t.Error(e)
	}
	fmt.Println(s)
}

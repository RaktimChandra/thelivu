package migrate

import (
	"testing"
	"testing/fstest"
)

func TestVersionsSorted(t *testing.T) {
	fsys := fstest.MapFS{
		"0002_b.up.sql": {}, "0001_a.up.sql": {}, "0001_a.down.sql": {}, "0010_c.up.sql": {}, "readme.txt": {},
	}
	v, err := versions(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"0001_a", "0002_b", "0010_c"}
	if len(v) != len(want) {
		t.Fatalf("got %v", v)
	}
	for i := range want {
		if v[i] != want[i] {
			t.Fatalf("got %v, want %v", v, want)
		}
	}
}

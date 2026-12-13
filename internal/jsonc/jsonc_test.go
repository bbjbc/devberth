package jsonc

import "testing"

func TestUnmarshal(t *testing.T) {
	src := []byte(`{
  // line comment
  "a": "http://x//y", /* block */
  "b": [1, 2,],
  "c": "quote \" // not a comment",
}`)
	var v struct {
		A string
		B []int
		C string
	}
	if err := Unmarshal(src, &v); err != nil {
		t.Fatal(err)
	}
	if v.A != "http://x//y" || len(v.B) != 2 || v.C != `quote " // not a comment` {
		t.Fatalf("got %+v", v)
	}
}

func TestUnmarshalAcceptsBOM(t *testing.T) {
	// Windows PowerShell 5.1 (Set-Content -Encoding utf8) and some editors write this mark.
	src := append([]byte("\xef\xbb\xbf"), []byte(`{"a": "x"}`)...)
	var v struct{ A string }
	if err := Unmarshal(src, &v); err != nil || v.A != "x" {
		t.Fatalf("got %+v, %v", v, err)
	}
}

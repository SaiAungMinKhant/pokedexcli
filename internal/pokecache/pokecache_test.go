package pokecache

import (
	"bytes"
	"testing"
)

func TestAddGet(t *testing.T) {
	c := NewCache()
	c.Add("https://example.com/1", []byte("one"))

	got, ok := c.Get("https://example.com/1")
	if !ok || !bytes.Equal(got, []byte("one")) {
		t.Errorf("Get = %q, %v; want %q, true", got, ok, "one")
	}
}

func TestGetMissing(t *testing.T) {
	c := NewCache()

	got, ok := c.Get("missing")
	if ok || got != nil {
		t.Errorf("Get = %q, %v; want nil, false", got, ok)
	}
}

func TestAddReplaces(t *testing.T) {
	c := NewCache()
	c.Add("k", []byte("old"))
	c.Add("k", []byte("new"))

	got, ok := c.Get("k")
	if !ok || !bytes.Equal(got, []byte("new")) {
		t.Errorf("Get = %q, %v; want %q, true", got, ok, "new")
	}
}

func TestKeysDoNotOverwrite(t *testing.T) {
	c := NewCache()
	c.Add("a", []byte("A"))
	c.Add("b", []byte("B"))

	for k, want := range map[string]string{"a": "A", "b": "B"} {
		got, ok := c.Get(k)
		if !ok || !bytes.Equal(got, []byte(want)) {
			t.Errorf("Get(%q) = %q, %v; want %q, true", k, got, ok, want)
		}
	}
}

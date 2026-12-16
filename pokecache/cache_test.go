package pokecache

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	interval := 10 * time.Millisecond
	c := NewCache(interval)
	want := Response{Count: 1}
	c.Add("key1", want)

	_, ok := c.Get("key1")
	if !ok {
		t.Errorf("expected key1 to exist")
	}

}

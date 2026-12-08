package pokecache

import (
	"testing"
	"bytes"
	"time"
)

func TestAdd(t *testing.T) {
	cases := []struct{
		name		string
		key 		string
		val			[]byte
		wait		time.Duration
	}{
		{
			name: "Add to empty Cache",
			key:		"token",
			val:		[]byte("abc-123"),
			wait: 0 * time.Second,
		},
		{
			name: "Add to existing Cache",
			key:		"new",
			val:		[]byte{0x01, 0x02},
			wait: 0 * time.Second,
		},
		{
			name: "Replace key",
			key: 		"new",
			val: 		[]byte("test again"),
			wait: 0 * time.Second,
		},
		{
			name: "Removed from cache",
			key:		"test",
			val:	[]byte("should be gone"),
			wait: 501 * time.Millisecond,
		},
	}
	
	interval := 500 * time.Millisecond
	cache := NewCache(interval)

	for _, c := range cases {

		t.Run(c.name, func(t *testing.T) {
			
			cache.Add(c.key, c.val)
			time.Sleep(c.wait)
			
			got, ok := cache.Get(c.key)
			if c.wait > interval {
				if ok {
					t.Fatalf("expected key %q to be reaped after %v", c.key, c.wait)
				}
				return
			}
			if !ok {
				t.Fatalf("expected to find key %q", c.key)
			}
			if !bytes.Equal(got, c.val) {
				t.Errorf("got %v, wanted %v", got, c.val)
			}
		})
	}
}

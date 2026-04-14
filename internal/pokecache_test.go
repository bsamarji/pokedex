package internal

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestAddGet(t *testing.T) {
	tests := map[string]struct {
		input struct {
			key string
			val []byte
		}
		output struct {
			key string
			val []byte
		}
	} {
		"add and get data": {
			input: struct {key string; val []byte}{
				key: "https://example.com", 
				val: []byte("testdata"),
			}, 
			output: struct {key string; val []byte}{
				key: "https://example.com",
				val: []byte("testdata"),
			},
		},
		"add and get with more data": {
			input: struct{key string; val []byte}{
				key: "https://example.com",
				val: []byte("moretestdata"),
			},
			output: struct {key string; val []byte}{
				key: "https://example.com",
				val: []byte("moretestdata"),
			},
		},
		"add and get empty value": {
			input: struct{key string; val []byte}{
				key: "https://example.com",
				val: []byte(""),
			},
			output: struct {key string; val []byte}{
				key: "https://example.com",
				val: []byte(""),
			},
		},
	}
	
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			cache := NewCache(5)
			cache.Add(test.input.key, test.input.val)
			result, ok := cache.Get(test.output.key)
			if !ok {
				t.Fatalf("expected to find key in cache")
			}
			diff := cmp.Diff(result, test.output.val) 
			if diff != "" {
				t.Fatalf("expected %v, got %v", test.output.val, result)
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	tests := map[string]struct {
		input struct {
			key string
			val []byte
		}
		output struct {
			key string
			val []byte
		} 
	} {
		"reap old data": {
			input: struct {key string; val []byte}{
				key: "https://example.com",
				val: []byte("oldtestdata"),
			},
			output: struct {key string; val []byte}{
				key: "https://example.com",
				val: nil,
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			cache := NewCache(5)
			cache.Add(test.input.key, test.input.val)

			time.Sleep(6 * time.Second)

			_, ok := cache.Get(test.output.key)
			if ok {
				t.Fatalf("expected entry with key %s to be reaped from cache", test.output.key)
			}
		})
	}
}

package mapIndex

import (
	"fmt"
	"sync"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/cowMap"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/mutexMap"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/shardedMap"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/syncMap"
)

func testMap(t *testing.T, m SafeMap[string, int], name string) {
	t.Run(name, func(t *testing.T) {

		m.Set("key1", 100)
		if value := m.Get("key1"); value != 100 {
			t.Errorf("Expected 100, got %d", value)
		}

		if !m.Has("key1") {
			t.Error("Expected key1 to exist")
		}
		if m.Has("nonexistent") {
			t.Error("Expected nonexistent key to not exist")
		}

		if value, exists := m.GetWithExists("key1"); !exists || value != 100 {
			t.Errorf("Expected (100, true), got (%d, %v)", value, exists)
		}
		if value, exists := m.GetWithExists("nonexistent"); exists || value != 0 {
			t.Errorf("Expected (0, false), got (%d, %v)", value, exists)
		}

		if size := m.Size(); size != 1 {
			t.Errorf("Expected size 1, got %d", size)
		}

		keys := m.Keys()
		values := m.Values()
		if len(keys) != 1 || keys[0] != "key1" {
			t.Errorf("Expected keys [key1], got %v", keys)
		}
		if len(values) != 1 || values[0] != 100 {
			t.Errorf("Expected values [100], got %v", values)
		}

		ranged := false
		m.Range(func(key string, value int) bool {
			if key == "key1" && value == 100 {
				ranged = true
			}
			return true
		})
		if !ranged {
			t.Error("Range did not iterate over key1")
		}

		m.Delete("key1")
		if m.Has("key1") {
			t.Error("Expected key1 to be deleted")
		}

		m.Set("key2", 200)
		m.Set("key3", 300)
		m.Clear()
		if m.Size() != 0 {
			t.Error("Expected size 0 after Clear")
		}
	})
}

func TestAllMaps(t *testing.T) {
	maps := []struct {
		name string
		m    SafeMap[string, int]
	}{
		{"MutexMap", mutexMap.New[string, int]()},
		{"SyncMap", syncMap.New[string, int]()},
		{"COWMap", cowMap.New[string, int]()},
		{"ShardedMap", shardedMap.New[string, int](16)},
	}

	for _, tc := range maps {
		testMap(t, tc.m, tc.name)
	}
}

func TestUpdateAll(t *testing.T) {
	maps := []struct {
		name string
		m    SafeMap[string, int]
	}{
		{"MutexMap", mutexMap.New[string, int]()},
		{"SyncMap", syncMap.New[string, int]()},
		{"COWMap", cowMap.New[string, int]()},
		{"ShardedMap", shardedMap.New[string, int](16)},
	}

	for _, tc := range maps {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.m

			m.Set("old1", 1)
			m.Set("old2", 2)
			if m.Size() != 2 {
				t.Errorf("Expected initial size 2, got %d", m.Size())
			}

			newData := map[string]int{
				"new1": 10,
				"new2": 20,
				"new3": 30,
			}

			m.UpdateAll(newData)

			if m.Size() != 3 {
				t.Errorf("Expected size 3 after UpdateAll, got %d", m.Size())
			}

			for k, v := range newData {
				if actual := m.Get(k); actual != v {
					t.Errorf("Expected %s=%d, got %d", k, v, actual)
				}
			}

			if m.Has("old1") || m.Has("old2") {
				t.Error("Old data should not exist after UpdateAll")
			}

			m.UpdateAll(map[string]int{})
			if m.Size() != 0 {
				t.Errorf("Expected size 0 after UpdateAll with empty map, got %d", m.Size())
			}
		})
	}
}

func TestConcurrentAccess(t *testing.T) {
	maps := []struct {
		name string
		m    SafeMap[int, string]
	}{
		{"MutexMap", mutexMap.New[int, string]()},
		{"SyncMap", syncMap.New[int, string]()},
		{"COWMap", cowMap.New[int, string]()},
		{"ShardedMap", shardedMap.New[int, string](16)},
	}

	for _, tc := range maps {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.m
			var wg sync.WaitGroup

			for i := 0; i < 100; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					m.Set(i, fmt.Sprintf("value_%d", i))
				}(i)
			}

			for i := 0; i < 100; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					m.Get(i)
				}(i)
			}

			wg.Wait()

			if m.Size() != 100 {
				t.Errorf("Expected size 100, got %d", m.Size())
			}
		})
	}
}

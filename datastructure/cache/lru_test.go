package cache

import "testing"

func TestLRU(t *testing.T) {
	cache := &lru{List: &pageList{}, Map: make(map[string]*pageNode)}
	for _, page := range []pageData{1, 2, 3} {
		cache.Set(page)
	}
	cache.Get("1")
	cache.Set(pageData(4))
	if _, exists := cache.Map["2"]; exists {
		t.Fatal("the least recently used page is still in the map")
	}

	cache.Set(pageData(2))
	if _, exists := cache.Map["3"]; exists || cache.Get("2").Int() != 2 {
		t.Fatal("reinserting an evicted page did not evict the current oldest page")
	}

	cache.Set(pageData(-1))
	cache.Set(pageData(-1))
	if len(cache.Map) != maxPageSize || cache.List.Size != maxPageSize {
		t.Fatalf("map size %d and list size %d should both be %d", len(cache.Map), cache.List.Size, maxPageSize)
	}
	for page, remaining := cache.List.Header, cache.List.Size; remaining > 0; page, remaining = page.Next, remaining-1 {
		if cache.Map[page.Val.String()] != page || page.Next.Pre != page || page.Pre.Next != page {
			t.Fatal("map and circular list disagree")
		}
	}
}

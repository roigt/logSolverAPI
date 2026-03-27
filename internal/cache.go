package internal

import "time"

type Cache struct {
	bug       string
	fix       string
	cause     string
	timeStart time.Time
}

func getFixBugInCache(bug string, cacheTable []*Cache) *Cache {
	for _, cache := range cacheTable {
		if cache.bug == bug {
			return cache
		}
	}
	return nil
}

func addBugInCache(cache *Cache, cacheTable *[]*Cache) {
	*cacheTable = append(*cacheTable, cache)
}

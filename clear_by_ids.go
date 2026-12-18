package beeorm

import (
	"fmt"
	"reflect"
)

func clearByIDs(engine *engineImplementation, entity Entity, ids ...uint64) {
	schema := initIfNeeded(engine.registry, entity).tableSchema
	cacheKeys := make([]string, len(ids))
	for i, id := range ids {
		cacheKeys[i] = schema.getCacheKey(id)
	}
	localCache, has := schema.GetLocalCache(engine)
	if !has && engine.hasRequestCache {
		has = true
		localCache = engine.GetLocalCache(requestCacheKey)
	}
	if has {
		localCache.Remove(cacheKeys...)
	}
	redisCache, has := schema.GetRedisCache(engine)
	if has {
		redisCache.Del(cacheKeys...)
	}
}

// clearCachedSearch removes the cached result of a cached query (CachedSearch / CachedSearchOne) for the given
// arguments. Flush keeps these results up to date, but rows written outside the ORM (raw SQL) are not in them
// until they are cleared; ClearCacheByIDs clears only the entity rows, not the cached lists of IDs.
func clearCachedSearch(engine *engineImplementation, entity Entity, indexName string, arguments ...interface{}) {
	entityType := reflect.TypeOf(entity)
	if entityType.Kind() == reflect.Ptr {
		entityType = entityType.Elem()
	}
	schema := getTableSchema(engine.registry, entityType)
	if schema == nil {
		panic(fmt.Errorf("entity '%s' is not registered", entityType.String()))
	}
	definition, has := schema.cachedIndexes[indexName]
	if !has {
		definition, has = schema.cachedIndexesOne[indexName]
	}
	if !has {
		panic(fmt.Errorf("index %s not found", indexName))
	}
	cacheKey := getCacheKeySearch(schema, indexName, NewWhere(definition.Query, arguments...).GetParameters()...)
	localCache, has := schema.GetLocalCache(engine)
	if !has && engine.hasRequestCache {
		has = true
		localCache = engine.GetLocalCache(requestCacheKey)
	}
	if has {
		localCache.Remove(cacheKey)
	}
	redisCache, has := schema.GetRedisCache(engine)
	if has {
		redisCache.Del(cacheKey)
	}
}

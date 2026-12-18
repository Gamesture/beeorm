package beeorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type clearCachedSearchEntity struct {
	ORM
	ID        uint
	Name      string       `orm:"length=100;unique=NameIndex"`
	Age       uint16       `orm:"index=AgeIndex"`
	IndexAge  *CachedQuery `query:":Age = ? ORDER BY ID"`
	IndexName *CachedQuery `queryOne:":Name = ?"`
}

func TestClearCachedSearchLocal(t *testing.T) {
	testClearCachedSearch(t, true, false)
}

func TestClearCachedSearchRedis(t *testing.T) {
	testClearCachedSearch(t, false, true)
}

func TestClearCachedSearchLocalRedis(t *testing.T) {
	testClearCachedSearch(t, true, true)
}

func testClearCachedSearch(t *testing.T, localCache bool, redisCache bool) {
	var entity *clearCachedSearchEntity
	engine := prepareTables(t, &Registry{}, 6, "", entity)
	schema := engine.GetRegistry().GetTableSchemaForEntity(entity).(*tableSchema)
	schema.localCacheName = ""
	schema.hasLocalCache = false
	if localCache {
		schema.localCacheName = "default"
		schema.hasLocalCache = true
	}
	schema.redisCacheName = ""
	schema.hasRedisCache = false
	if redisCache {
		schema.redisCacheName = "default"
		schema.hasRedisCache = true
	}

	engine.Flush(&clearCachedSearchEntity{Name: "a", Age: 10}, &clearCachedSearchEntity{Name: "b", Age: 20})

	var rows []*clearCachedSearchEntity
	assert.Equal(t, 1, engine.CachedSearch(&rows, "IndexAge", nil, 10))
	one := &clearCachedSearchEntity{}
	assert.False(t, engine.CachedSearchOne(one, "IndexName", "c"))

	// rows written outside the ORM are not in the cached results
	engine.GetMysql().Exec("INSERT INTO `clearCachedSearchEntity` (`Name`, `Age`) VALUES (?, ?)", "c", 10)
	assert.Equal(t, 1, engine.CachedSearch(&rows, "IndexAge", nil, 10))
	assert.False(t, engine.CachedSearchOne(one, "IndexName", "c"))

	// clearing other arguments changes nothing
	engine.ClearCachedSearch(entity, "IndexAge", 20)
	assert.Equal(t, 1, engine.CachedSearch(&rows, "IndexAge", nil, 10))

	engine.ClearCachedSearch(entity, "IndexAge", 10)
	assert.Equal(t, 2, engine.CachedSearch(&rows, "IndexAge", nil, 10))
	assert.Equal(t, "c", rows[1].Name)

	engine.ClearCachedSearch(entity, "IndexName", "c")
	assert.True(t, engine.CachedSearchOne(one, "IndexName", "c"))
	assert.Equal(t, uint16(10), one.Age)

	assert.PanicsWithError(t, "index IndexMissing not found", func() {
		engine.ClearCachedSearch(entity, "IndexMissing", 10)
	})
}

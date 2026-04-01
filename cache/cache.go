package cache

type Cache interface {
	Get(key string) (any, bool)
	Put(key string, val any)
	Delete(key string) bool
}

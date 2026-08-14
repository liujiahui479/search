package mapIndex

type SafeMap[K comparable, V any] interface {
	Get(key K) V
	GetWithExists(key K) (V, bool)
	Set(key K, value V)
	Delete(key K)
	GetAll() map[K]V
	Clear()
	UpdateAll(data map[K]V)
	Size() int
	Keys() []K
	Values() []V
	Has(key K) bool
	Range(fn func(key K, value V) bool)
}

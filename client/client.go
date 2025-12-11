package client

type Client[K comparable, V any] interface {
	Init(capacity int)
	Get(key K) (V, bool)
	Set(key K, value V)
	Name() string
	Close()
}

// type TypeWrapper[T any] interface {
// 	ToBytes() []byte
// 	FromBytes([]byte) error
// 	Value() T
// }

// type NewClient[K TypeWrapper[_innerKey], V TypeWrapper[any], _innerKey comparable] interface {
// 	Init(capacity int)
// 	Get(key K) (V, bool)
// 	Set(key K, value V)
// 	Name() string
// 	Close()
// }

// type StringWrapper string

// func (sw StringWrapper) ToBytes() []byte {
// 	return []byte(sw)
// }

// func (sw *StringWrapper) FromBytes(b []byte) error {
// 	*sw = StringWrapper(b)
// 	return nil
// }

// func (sw StringWrapper) Value() string {
// 	return string(sw)
// }

// var _ TypeWrapper[string] = (*StringWrapper)(nil)

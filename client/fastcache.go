package client

import (
	"encoding"

	"github.com/VictoriaMetrics/fastcache"
)

const chunkSize = 64 * 1024

type FastCache[K comparable, V any] struct {
	client *fastcache.Cache
}

func (fc *FastCache[K, V]) Init(capacity int) {
	fc.client = fastcache.New(chunkSize * capacity / chunkSize)
}

func (fc *FastCache[K, V]) Name() string {
	return "fastcache"
}

func (fc *FastCache[K, V]) Get(key K) (V, bool) {
	keyAsBinaryMarshaler, ok := any(key).(encoding.BinaryMarshaler)
	if !ok {
		panic("key could not be casted to encoding.BinaryMarshaler")
	}

	b, err := keyAsBinaryMarshaler.MarshalBinary()
	if err != nil {
		panic(err)
	}
	dst, found := fc.client.HasGet(nil, b)

	var value V

	if !found {
		// return zero value
		return value, false
	}

	valueAsBinaryUnmarshaler, ok := any(&value).(encoding.BinaryUnmarshaler)
	if !ok {
		panic("value could not be casted to encoding.BinaryUnmarshaler")
	}

	if err := valueAsBinaryUnmarshaler.UnmarshalBinary(dst); err != nil {
		panic(err)
	}

	return value, true
}

func (fc *FastCache[K, V]) Set(key K, value V) {
	keyAsBinaryMarshaler, ok := any(key).(encoding.BinaryMarshaler)
	if !ok {
		panic("key could not be casted to encoding.BinaryMarshaler")
	}

	keyBytes, err := keyAsBinaryMarshaler.MarshalBinary()
	if err != nil {
		panic(err)
	}

	valueAsBinaryMarshaler, ok := any(value).(encoding.BinaryMarshaler)
	if !ok {
		panic("value could not be casted to encoding.BinaryMarshaler")
	}

	valueBytes, err := valueAsBinaryMarshaler.MarshalBinary()
	if err != nil {
		panic(err)
	}

	fc.client.Set(keyBytes, valueBytes)
}

func (fc *FastCache[K, V]) Close() {
	fc.client = nil
}

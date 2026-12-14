package main

import (
	"errors"
	"github.com/dgraph-io/badger/v4"
)

var ErrKeyNotFound = errors.New("Key not found")

type FeatureFlagStore interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
	List() ([]string, error)
}

type badgerStore struct {
	db *badger.DB
}

func (s *badgerStore) Get(key string) (string, error) {
	var val string
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(key))
		if err != nil {
			return err
		}
		return item.Value(func(raw []byte) error {
			val = string(raw)
			return nil
		})
	})
	if err != nil {
		if errors.Is(err, badger.ErrKeyNotFound) {
			return "", ErrKeyNotFound
		}
		return "", err
	}
	return val, nil
}

func (s *badgerStore) Set(key, value string) error {
	return s.db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(key), []byte(value))
	})
}

func (s *badgerStore) Delete(key string) error {
	return s.db.Update(func(txn *badger.Txn) error {
		return txn.Delete([]byte(key))
	})
}

func (s *badgerStore) List() ([]string, error) {
	var keys []string
	err := s.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = false
		it := txn.NewIterator(opts)
		defer it.Close()
		for it.Rewind(); it.Valid(); it.Next() {
			keys = append(keys, string(it.Item().Key()))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return keys, nil
}

type fakeStore struct {
	flags map[string]string
}

func newFakeStore() *fakeStore {
	return &fakeStore{flags: make(map[string]string)}
}

func (f *fakeStore) Get(key string) (string, error) {
	val, ok := f.flags[key]
	if !ok {
		return "", ErrKeyNotFound
	}
	return val, nil
}

func (f *fakeStore) Set(key, value string) error {
	f.flags[key] = value
	return nil
}

func (f *fakeStore) Delete(key string) error {
	delete(f.flags, key)
	return nil
}

func (f *fakeStore) List() ([]string, error) {
	keys := make([]string, 0, len(f.flags))
	for k := range f.flags {
		keys = append(keys, k)
	}
	return keys, nil
}

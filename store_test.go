package main

import (
	"testing"

	"github.com/dgraph-io/badger/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFakeStore_Get(t *testing.T) {
	f := newFakeStore()
	require.NoError(t, f.Set("key1", "value1"))

	tests := []struct {
		name    string
		key     string
		want    string
		wantErr bool
	}{
		{name: "existing key returns its value", key: "key1", want: "value1"},
		{name: "missing key returns ErrKeyNotFound", key: "missing", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := f.Get(tt.key)
			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrKeyNotFound)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFakeStore_Set(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
		pre   map[string]string
		want  string
	}{
		{name: "sets a new key", key: "k1", value: "v1", want: "v1"},
		{name: "overwrites an existing key", key: "k1", value: "v2", pre: map[string]string{"k1": "v1"}, want: "v2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.pre {
				require.NoError(t, f.Set(k, v))
			}
			require.NoError(t, f.Set(tt.key, tt.value))
			got, err := f.Get(tt.key)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFakeStore_Delete(t *testing.T) {
	tests := []struct {
		name string
		seed map[string]string
		key  string
	}{
		{name: "deletes an existing key", seed: map[string]string{"k1": "v1"}, key: "k1"},
		{name: "deleting a missing key is a no-op", key: "missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.seed {
				require.NoError(t, f.Set(k, v))
			}
			require.NoError(t, f.Delete(tt.key))
			_, err := f.Get(tt.key)
			require.Error(t, err)
			assert.ErrorIs(t, err, ErrKeyNotFound)
		})
	}
}

func TestFakeStore_List(t *testing.T) {
	tests := []struct {
		name string
		seed map[string]string
		want []string
	}{
		{name: "empty store returns empty list", seed: nil, want: []string{}},
		{name: "lists all keys", seed: map[string]string{"a": "1", "b": "2", "c": "3"}, want: []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.seed {
				require.NoError(t, f.Set(k, v))
			}
			keys, err := f.List()
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, keys)
		})
	}
}

func newTestBadgerStore(t *testing.T) *badgerStore {
	t.Helper()
	dir := t.TempDir()
	db, err := badger.Open(badger.DefaultOptions(dir))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return &badgerStore{db: db}
}

func TestBadgerStore_Get(t *testing.T) {
	s := newTestBadgerStore(t)
	require.NoError(t, s.Set("key1", "value1"))

	tests := []struct {
		name    string
		key     string
		want    string
		wantErr bool
	}{
		{name: "existing key returns its value", key: "key1", want: "value1"},
		{name: "missing key returns ErrKeyNotFound", key: "missing", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Get(tt.key)
			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrKeyNotFound)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBadgerStore_Set(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
		pre   map[string]string
		want  string
	}{
		{name: "sets a new key", key: "k1", value: "v1", want: "v1"},
		{name: "overwrites an existing key", key: "k1", value: "v2", pre: map[string]string{"k1": "v1"}, want: "v2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestBadgerStore(t)
			for k, v := range tt.pre {
				require.NoError(t, s.Set(k, v))
			}
			require.NoError(t, s.Set(tt.key, tt.value))
			got, err := s.Get(tt.key)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBadgerStore_Delete(t *testing.T) {
	tests := []struct {
		name string
		seed map[string]string
		key  string
	}{
		{name: "deletes an existing key", seed: map[string]string{"k1": "v1"}, key: "k1"},
		{name: "deleting a missing key is a no-op", key: "missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestBadgerStore(t)
			for k, v := range tt.seed {
				require.NoError(t, s.Set(k, v))
			}
			require.NoError(t, s.Delete(tt.key))
			_, err := s.Get(tt.key)
			require.Error(t, err)
			assert.ErrorIs(t, err, ErrKeyNotFound)
		})
	}
}

func TestBadgerStore_List(t *testing.T) {
	tests := []struct {
		name string
		seed map[string]string
		want []string
	}{
		{name: "empty store returns empty list", seed: nil, want: []string{}},
		{name: "lists all keys", seed: map[string]string{"a": "1", "b": "2", "c": "3"}, want: []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestBadgerStore(t)
			for k, v := range tt.seed {
				require.NoError(t, s.Set(k, v))
			}
			keys, err := s.List()
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, keys)
		})
	}
}

func TestBadgerStore_Close(t *testing.T) {
	dir := t.TempDir()
	db, err := badger.Open(badger.DefaultOptions(dir))
	require.NoError(t, err)
	s := &badgerStore{db: db}
	require.NoError(t, s.Set("x", "y"))
	require.NoError(t, db.Close())

	_, err = s.Get("x")
	require.Error(t, err)
}

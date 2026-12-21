package libp2p

import (
	"context"
	"strings"
	"sync"

	"github.com/google/btree"
	ds "github.com/ipfs/go-datastore"
	dsq "github.com/ipfs/go-datastore/query"
)

var _ ds.Batching = (*orderedDatastore)(nil)

type orderedEntry struct {
	key   string
	value []byte
}

// orderedDatastore keeps provider record keys in a B-tree so a lookup can seek
// to a key's provider records instead of scanning the whole store.
type orderedDatastore struct {
	tree *btree.BTreeG[orderedEntry]
	mu   sync.RWMutex
}

func newOrderedDatastore() *orderedDatastore {
	return &orderedDatastore{
		tree: btree.NewG(32, func(a, b orderedEntry) bool { return a.key < b.key }),
	}
}

func (d *orderedDatastore) Put(_ context.Context, key ds.Key, value []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tree.ReplaceOrInsert(orderedEntry{key: key.String(), value: value})
	return nil
}

func (d *orderedDatastore) Sync(context.Context, ds.Key) error {
	return nil
}

func (d *orderedDatastore) Get(_ context.Context, key ds.Key) ([]byte, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	e, ok := d.tree.Get(orderedEntry{key: key.String()})
	if !ok {
		return nil, ds.ErrNotFound
	}
	return e.value, nil
}

func (d *orderedDatastore) Has(_ context.Context, key ds.Key) (bool, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.tree.Has(orderedEntry{key: key.String()}), nil
}

func (d *orderedDatastore) GetSize(ctx context.Context, key ds.Key) (int, error) {
	value, err := d.Get(ctx, key)
	if err != nil {
		return -1, err
	}
	return len(value), nil
}

func (d *orderedDatastore) Delete(_ context.Context, key ds.Key) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tree.Delete(orderedEntry{key: key.String()})
	return nil
}

func (d *orderedDatastore) Query(_ context.Context, q dsq.Query) (dsq.Results, error) {
	// Like NaiveQueryApply, match only descendants unless the prefix is root.
	prefix := ds.NewKey(q.Prefix).String()
	if prefix == "/" {
		prefix = ""
	} else {
		prefix += "/"
	}

	entries := []dsq.Entry{}
	// Release the lock before returning results: the provider manager can delete
	// expired records while reading them.
	d.mu.RLock()
	d.tree.AscendGreaterOrEqual(orderedEntry{key: prefix}, func(e orderedEntry) bool {
		if !strings.HasPrefix(e.key, prefix) {
			return false
		}
		entry := dsq.Entry{Key: e.key, Size: len(e.value)}
		if !q.KeysOnly {
			entry.Value = e.value
		}
		entries = append(entries, entry)
		return true
	})
	d.mu.RUnlock()

	r := dsq.ResultsWithEntries(q, entries)
	q.Prefix = ""
	return dsq.NaiveQueryApply(q, r), nil
}

func (d *orderedDatastore) Batch(context.Context) (ds.Batch, error) {
	return ds.NewBasicBatch(d), nil
}

func (d *orderedDatastore) Close() error {
	return nil
}

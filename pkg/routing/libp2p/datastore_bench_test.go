package libp2p

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/go-openapi/testify/v2/require"
	ds "github.com/ipfs/go-datastore"
	"github.com/ipfs/go-datastore/sync"
	"github.com/libp2p/go-libp2p-kad-dht/records"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/host/peerstore/pstoremem"
	mh "github.com/multiformats/go-multihash"
)

func BenchmarkProviderLookup(b *testing.B) {
	stores := []struct {
		new  func() ds.Batching
		name string
	}{
		{name: "map", new: func() ds.Batching { return sync.MutexWrap(ds.NewMapDatastore()) }},
		{name: "ordered", new: func() ds.Batching { return newOrderedDatastore() }},
	}
	for _, n := range []int{10_000, 100_000, 300_000} {
		for _, store := range stores {
			b.Run(fmt.Sprintf("records=%d/store=%s", n, store.name), func(b *testing.B) {
				benchmarkProviderLookup(b, store.new(), n)
			})
		}
	}
}

func benchmarkProviderLookup(b *testing.B, store ds.Batching, n int) {
	const fanout = 13

	ctx := b.Context()
	b.Cleanup(func() { require.NoError(b, store.Close()) })
	ps, err := pstoremem.NewPeerstore()
	require.NoError(b, err)
	b.Cleanup(func() { require.NoError(b, ps.Close()) })
	local := peer.ID(benchmarkMultihash(b, "local"))
	seeder, err := records.NewProviderManager(local, ps, store)
	require.NoError(b, err)
	b.Cleanup(func() { require.NoError(b, seeder.Close()) })

	peers := make([]peer.ID, fanout)
	for i := range peers {
		peers[i] = peer.ID(benchmarkMultihash(b, "peer/"+strconv.Itoa(i)))
	}
	keys := make([]mh.Multihash, (n+fanout-1)/fanout)
	for i := range keys {
		keys[i] = benchmarkMultihash(b, "key/"+strconv.Itoa(i))
	}
	for i := range n {
		err := seeder.AddProvider(ctx, keys[i/fanout], peer.AddrInfo{ID: peers[i%fanout]})
		require.NoError(b, err)
	}
	// Close flushes the last batch. A fresh manager has no pending writes.
	require.NoError(b, seeder.Close())
	pm, err := records.NewProviderManager(local, ps, store)
	require.NoError(b, err)
	b.Cleanup(func() { require.NoError(b, pm.Close()) })

	// Validate a full key and the last key without warming any timed keys.
	fullKeys := n / fanout
	for i := fullKeys - 1; i < len(keys); i++ {
		got, err := pm.GetProviders(ctx, keys[i])
		require.NoError(b, err)
		ids := make([]peer.ID, 0, len(got))
		for _, provider := range got {
			ids = append(ids, provider.ID)
		}
		require.ElementsMatch(b, peers[:min(fanout, n-i*fanout)], ids)
	}

	// Cycle over more keys than the provider manager's 256-entry LRU can hold.
	for i := 0; b.Loop(); i++ {
		got, err := pm.GetProviders(ctx, keys[i%(fullKeys-1)])
		if err != nil || len(got) != fanout {
			b.Fatalf("provider lookup returned %d providers, want %d (error: %v)", len(got), fanout, err)
		}
	}
}

func benchmarkMultihash(b *testing.B, value string) mh.Multihash {
	b.Helper()

	hash, err := mh.Sum([]byte(value), mh.SHA2_256, -1)
	require.NoError(b, err)
	return hash
}

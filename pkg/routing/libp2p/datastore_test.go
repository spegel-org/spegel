package libp2p

import (
	"fmt"
	"testing"

	"github.com/go-openapi/testify/v2/require"
	ds "github.com/ipfs/go-datastore"
	dsq "github.com/ipfs/go-datastore/query"
	"github.com/ipfs/go-datastore/test"
)

func TestOrderedDatastoreSuite(t *testing.T) {
	t.Parallel()

	dstest.SubtestAll(t, newOrderedDatastore())
}

func TestOrderedDatastoreQueryPrefix(t *testing.T) {
	t.Parallel()

	keys := []string{
		"/",
		"/bar",
		"/bar/baz",
		"/bar/baz/qux",
		"/barbaz",
		"/barbaz/qux",
		"/foo/bar",
		"/providers/A/peer1",
		"/providers/AB/peer1",
		"/providers/AB/peer2",
		"/providers/ABC/peer1",
	}
	tests := []struct {
		prefix string
		want   []string
	}{
		{prefix: "", want: keys},
		{prefix: "/", want: keys},
		{prefix: "/bar/..", want: keys},
		{prefix: "/bar", want: []string{"/bar/baz", "/bar/baz/qux"}},
		{prefix: "bar", want: []string{"/bar/baz", "/bar/baz/qux"}},
		{prefix: "/bar/", want: []string{"/bar/baz", "/bar/baz/qux"}},
		{prefix: "foo//../bar/.", want: []string{"/bar/baz", "/bar/baz/qux"}},
		{prefix: "/ba", want: []string{}},
		{prefix: "/providers/AB", want: []string{"/providers/AB/peer1", "/providers/AB/peer2"}},
		{prefix: "/providers", want: keys[7:]},
		{prefix: "/missing", want: []string{}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("prefix %q", tt.prefix), func(t *testing.T) {
			t.Parallel()

			ordered := newOrderedDatastore()
			naive := ds.NewMapDatastore()
			for _, key := range keys {
				require.NoError(t, ordered.Put(t.Context(), ds.NewKey(key), []byte(key)))
				require.NoError(t, naive.Put(t.Context(), ds.NewKey(key), []byte(key)))
			}
			q := dsq.Query{Prefix: tt.prefix, Orders: []dsq.Order{dsq.OrderByKey{}}}
			orderedEntries := queryEntries(t, ordered, q)
			require.Equal(t, queryEntries(t, naive, q), orderedEntries)
			got := make([]string, 0, len(orderedEntries))
			for _, entry := range orderedEntries {
				got = append(got, entry.Key)
			}
			require.Equal(t, tt.want, got)
		})
	}
}

func queryEntries(t *testing.T, store ds.Datastore, q dsq.Query) []dsq.Entry {
	t.Helper()

	results, err := store.Query(t.Context(), q)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, results.Close()) })
	require.Equal(t, q, results.Query())
	entries, err := results.Rest()
	require.NoError(t, err)
	return entries
}

func TestOrderedDatastoreQuerySnapshot(t *testing.T) {
	t.Parallel()

	store := newOrderedDatastore()
	first := ds.NewKey("/providers/AB/peer1")
	second := ds.NewKey("/providers/AB/peer2")
	value := []byte("provider")
	require.NoError(t, store.Put(t.Context(), first, value))
	require.NoError(t, store.Put(t.Context(), second, value))

	results, err := store.Query(t.Context(), dsq.Query{Prefix: "/providers/AB"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, results.Close()) })

	result, ok := results.NextSync()
	require.True(t, ok)
	require.NoError(t, result.Error)
	require.NoError(t, store.Delete(t.Context(), first))
	require.NoError(t, store.Delete(t.Context(), second))
	require.NoError(t, store.Put(t.Context(), ds.NewKey("/providers/AB/peer3"), value))
	entries, err := results.Rest()
	require.NoError(t, err)
	require.ElementsMatch(t, []dsq.Entry{
		{Key: first.String(), Value: value, Size: len(value)},
		{Key: second.String(), Value: value, Size: len(value)},
	}, append(entries, result.Entry))
}

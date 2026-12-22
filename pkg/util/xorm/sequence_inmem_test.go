package xorm

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInMemSequenceConcurrentSameSequence(t *testing.T) {
	const workers, calls = 50, 200

	g := newInMemSequenceGenerator()
	results := make([][]int64, workers)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			vals := make([]int64, 0, calls)
			for i := 0; i < calls; i++ {
				v, err := g.Next(context.Background(), "t", "id")
				if err != nil {
					t.Error(err)
					return
				}
				vals = append(vals, v)
			}
			results[w] = vals
		}()
	}
	wg.Wait()

	all := make([]int64, 0, workers*calls)
	for _, r := range results {
		all = append(all, r...)
	}
	require.Len(t, all, workers*calls)
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	for i, v := range all {
		require.Equal(t, int64(i+1), v, "gap or duplicate at index %d", i)
	}
	require.Equal(t, int64(workers*calls), all[len(all)-1])
}

func TestInMemSequenceConcurrentIndependentSequences(t *testing.T) {
	const names, workersPerName, calls = 5, 10, 100

	g := newInMemSequenceGenerator()
	results := make([][][]int64, names)
	for n := range results {
		results[n] = make([][]int64, workersPerName)
	}

	var wg sync.WaitGroup
	for n := 0; n < names; n++ {
		for w := 0; w < workersPerName; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				table := fmt.Sprintf("table_%d", n)
				for i := 0; i < calls; i++ {
					v, err := g.Next(context.Background(), table, "id")
					if err != nil {
						t.Error(err)
						return
					}
					results[n][w] = append(results[n][w], v)
				}
			}()
		}
	}
	wg.Wait()

	for n := 0; n < names; n++ {
		var all []int64
		for _, r := range results[n] {
			all = append(all, r...)
		}
		sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
		require.Len(t, all, workersPerName*calls)
		for i, v := range all {
			require.Equal(t, int64(i+1), v, "sequence %d: gap or duplicate at index %d", n, i)
		}
	}
}

func TestInMemSequenceMigrationLogDoesNotTouchCounters(t *testing.T) {
	g := newInMemSequenceGenerator()

	var wg sync.WaitGroup
	for w := 0; w < 10; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				_, err := g.Next(context.Background(), "migration_log", "id")
				if err != nil {
					t.Error(err)
					return
				}
				_, err = g.Next(context.Background(), "other", "id")
				if err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()

	g.sequencesMu.Lock()
	defer g.sequencesMu.Unlock()
	require.Len(t, g.nextValues, 1)
	require.Equal(t, 1001, g.nextValues["other:id"])
}

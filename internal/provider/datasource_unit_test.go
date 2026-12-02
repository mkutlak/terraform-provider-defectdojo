package provider

import (
	"errors"
	"testing"

	"gotest.tools/v3/assert"
)

func TestListAllPagesReadsEveryPage(t *testing.T) {
	pages := map[int][]int{0: {1, 2}, 2: {3, 4}, 4: {5}}
	var offsets []int

	got, err := listAllPages(func(offset int) ([]int, bool, error) {
		offsets = append(offsets, offset)
		return pages[offset], offset < 4, nil
	})

	assert.NilError(t, err)
	assert.DeepEqual(t, got, []int{1, 2, 3, 4, 5})
	assert.DeepEqual(t, offsets, []int{0, 2, 4})
}

func TestListAllPagesReadsSinglePage(t *testing.T) {
	calls := 0

	got, err := listAllPages(func(offset int) ([]string, bool, error) {
		calls++
		return []string{"admin"}, false, nil
	})

	assert.NilError(t, err)
	assert.DeepEqual(t, got, []string{"admin"})
	assert.Equal(t, calls, 1)
}

func TestListAllPagesReturnsErrorOnLaterPage(t *testing.T) {
	wantErr := errors.New("unexpected API response: status 500")

	got, err := listAllPages(func(offset int) ([]int, bool, error) {
		if offset > 0 {
			return nil, false, wantErr
		}
		return []int{1, 2}, true, nil
	})

	assert.ErrorIs(t, err, wantErr)
	assert.Assert(t, got == nil)
}

// A server that reports a next page but returns no results must not cause an endless loop.
func TestListAllPagesStopsOnEmptyPage(t *testing.T) {
	calls := 0

	got, err := listAllPages(func(offset int) ([]int, bool, error) {
		calls++
		return nil, true, nil
	})

	assert.NilError(t, err)
	assert.Equal(t, len(got), 0)
	assert.Equal(t, calls, 1)
}

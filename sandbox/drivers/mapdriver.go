package drivers

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
)

// Examples for v1/docs/drivers/data/custom.md: a driver written from scratch.

// #region map-driver
// MapDriver keeps records in a map, keyed by ID. Swap the map for any
// key-value store: a cache, Redis, an API that fetches and saves by ID.
type MapDriver[T core.Model] struct {
	mu      sync.RWMutex
	records map[string]T
	lastID  uint64
}

func NewMapDriver[T core.Model](seed ...T) *MapDriver[T] {
	d := &MapDriver[T]{records: map[string]T{}}
	for i := range seed {
		if _, err := d.Create(context.Background(), &seed[i]); err != nil {
			panic(err)
		}
	}
	return d
}

// The compiler checks MapDriver is a driver.
var _ driver.IDriver[Planet] = (*MapDriver[Planet])(nil)

// #endregion map-driver

// #region find
func (d *MapDriver[T]) FindByID(ctx context.Context, id string, relations ...string) (*T, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	record, ok := d.records[id]
	if !ok {
		return nil, fmt.Errorf("record %s: %w", id, driver.ErrNotFound)
	}
	return &record, nil // a copy: changing it doesn't change the store
}

// #endregion find

// #region create
// hasID reports whether a model already has an ID. Integer IDs use 0 for
// "not assigned yet".
func hasID(id string) bool { return id != "" && id != "0" }

func (d *MapDriver[T]) Create(ctx context.Context, models ...*T) ([]*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, m := range models {
		if m == nil {
			continue
		}
		id := core.GetID(m)
		if !hasID(id) {
			d.lastID++
			id = strconv.FormatUint(d.lastID, 10)
			if err := core.SetID(m, id); err != nil {
				return nil, err
			}
		} else if _, taken := d.records[id]; taken {
			return nil, fmt.Errorf("record %s already exists", id)
		} else if n, err := strconv.ParseUint(id, 10, 64); err == nil {
			d.lastID = max(d.lastID, n)
		}
		d.records[id] = *m
	}
	return models, nil
}

// #endregion create

// #region update
func (d *MapDriver[T]) Update(ctx context.Context, models ...*T) ([]*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	// Check every record exists before changing any of them.
	for _, m := range models {
		if m == nil {
			continue
		}
		if id := core.GetID(m); !d.exists(id) {
			return nil, fmt.Errorf("record %s: %w", id, driver.ErrNotFound)
		}
	}
	for _, m := range models {
		if m != nil {
			d.records[core.GetID(m)] = *m
		}
	}
	return models, nil
}

func (d *MapDriver[T]) exists(id string) bool {
	_, ok := d.records[id]
	return ok
}

// Upsert creates the models without an ID and replaces the others.
func (d *MapDriver[T]) Upsert(ctx context.Context, models ...*T) ([]*T, error) {
	for _, m := range models {
		if m == nil {
			continue
		}
		d.mu.RLock()
		exists := d.exists(core.GetID(m))
		d.mu.RUnlock()
		var err error
		if exists {
			_, err = d.Update(ctx, m)
		} else {
			_, err = d.Create(ctx, m)
		}
		if err != nil {
			return nil, err
		}
	}
	return models, nil
}

// #endregion update

// #region delete
func (d *MapDriver[T]) Delete(ctx context.Context, models ...*T) error {
	ids := make([]string, 0, len(models))
	for _, m := range models {
		if m == nil {
			continue
		}
		id := core.GetID(m)
		if !hasID(id) {
			return errors.New("delete: a record without an ID")
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return errors.New("delete: no records to delete")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, id := range ids {
		delete(d.records, id) // a record that's already gone is fine
	}
	return nil
}

// #endregion delete

// #region query
func (d *MapDriver[T]) Query(ctx context.Context, q driver.Query) (*driver.Page[T], error) {
	d.mu.RLock()
	rows := make([]T, 0, len(d.records))
	for _, record := range d.records {
		rows = append(rows, record)
	}
	d.mu.RUnlock()

	// A map has no order: sort by ID, so pages don't shuffle between requests.
	slices.SortFunc(rows, func(a, b T) int {
		idA, idB := core.GetID(&a), core.GetID(&b)
		return cmp.Or(cmp.Compare(len(idA), len(idB)), strings.Compare(idA, idB))
	})

	// Filtering, searching, sorting and paging a list in memory is what the
	// slice driver does, so hand it the rows.
	return slicedriver.NewSliceDriver(&rows, nil).Query(ctx, q)
}

// #endregion query

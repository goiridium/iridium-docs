package drivers

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/iridiumgo/iridium/core/driver"
)

// Examples for v1/docs/drivers/data/custom.md: answering driver.Query by hand.

// #region catalogue
// Catalogue is a read-only driver over a list that never changes.
type Catalogue struct {
	planets []Planet
}

var errReadOnly = errors.New("the catalogue is read-only")

func (c Catalogue) Create(context.Context, ...*Planet) ([]*Planet, error) { return nil, errReadOnly }
func (c Catalogue) Update(context.Context, ...*Planet) ([]*Planet, error) { return nil, errReadOnly }
func (c Catalogue) Upsert(context.Context, ...*Planet) ([]*Planet, error) { return nil, errReadOnly }
func (c Catalogue) Delete(context.Context, ...*Planet) error              { return errReadOnly }

func (c Catalogue) FindByID(ctx context.Context, id string, relations ...string) (*Planet, error) {
	for _, p := range c.planets {
		if p.GetID() == id {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("planet %s: %w", id, driver.ErrNotFound)
}

// #endregion catalogue

// #region catalogue-query
func (c Catalogue) Query(ctx context.Context, q driver.Query) (*driver.Page[Planet], error) {
	rows := make([]Planet, 0, len(c.planets))
	for _, p := range c.planets {
		ok, err := matches(p, q)
		if err != nil {
			return nil, err
		}
		if ok {
			rows = append(rows, p)
		}
	}

	slices.SortStableFunc(rows, func(a, b Planet) int {
		for _, s := range q.Sorts {
			var order int
			switch s.Field {
			case "Name":
				order = strings.Compare(a.Name, b.Name)
			case "Moons":
				order = cmp.Compare(a.Moons, b.Moons)
			}
			if s.Direction.Desc() {
				order = -order
			}
			if order != 0 {
				return order
			}
		}
		return cmp.Compare(a.ID, b.ID) // equal rows keep a stable order
	})

	total := len(rows)
	start := min(max(q.Offset, 0), total)
	end := min(start+max(q.Limit, 1), total)
	return &driver.Page[Planet]{Models: rows[start:end], Total: int64(total)}, nil
}

// matches reports whether p passes every filter and, when there is a search,
// matches it in one of the searched fields.
func matches(p Planet, q driver.Query) (bool, error) {
	for _, f := range q.Filters {
		if len(f.Values) == 0 {
			continue // a filter the user hasn't set
		}
		switch f.Name {
		case "Kind":
			if !slices.Contains(f.Values, p.Kind) {
				return false, nil
			}
		default:
			return false, fmt.Errorf("catalogue: no filter %q", f.Name)
		}
	}

	if q.Search.Value == "" {
		return true, nil
	}
	term := strings.ToLower(q.Search.Value)
	for _, field := range q.Search.Fields {
		if field == "Name" && strings.Contains(strings.ToLower(p.Name), term) {
			return true, nil
		}
	}
	return false, nil
}

// #endregion catalogue-query

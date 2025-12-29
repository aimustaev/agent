package mem

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"listsapi/internal/model"
)

var ErrNotFound = errors.New("not found")

type ListRepo struct {
	byID map[string]*model.List
}

func NewListRepo() *ListRepo {
	return &ListRepo{
		byID: make(map[string]*model.List),
	}
}

func (r *ListRepo) Create(title string) (model.List, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	l := &model.List{
		ID:        id,
		Title:     title,
		CreatedAt: now,
	}
	r.byID[id] = l
	return *l, nil
}

func (r *ListRepo) GetByID(id string) (model.List, error) {
	l, ok := r.byID[id]
	if !ok {
		return model.List{}, ErrNotFound
	}
	return *l, nil
}

func (r *ListRepo) UpdateTitle(id, title string) (model.List, error) {
	l, ok := r.byID[id]
	if !ok {
		return model.List{}, ErrNotFound
	}
	l.Title = title
	return *l, nil
}

func (r *ListRepo) Delete(id string) error {
	if _, ok := r.byID[id]; !ok {
		return ErrNotFound
	}
	delete(r.byID, id)
	return nil
}

func (r *ListRepo) List(limit, offset int) ([]model.List, int, error) {
	total := len(r.byID)
	if offset > total {
		return []model.List{}, total, nil
	}

	all := make([]model.List, 0, total)
	for _, l := range r.byID {
		all = append(all, *l)
	}

	start := offset
	end := total
	if limit > 0 && start+limit < end {
		end = start + limit
	}
	if start < 0 {
		start = 0
	}
	if start > end {
		start = end
	}
	return all[start:end], total, nil
}

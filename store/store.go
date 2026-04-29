package store

import (
	"errors"
	"sort"
	"sync"

	"github.com/aabhash-malviya/monaire-todo/model"
)

type Store struct {
	mu     sync.Mutex
	todos  map[int]model.Todo
	nextID int
}

func NewStore() *Store {
	return &Store{
		todos:  make(map[int]model.Todo),
		nextID: 1,
	}
}

func (s *Store) Create(todo model.Todo) model.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo.ID = s.nextID
	s.nextID++
	s.todos[todo.ID] = todo
	return todo
}

func (s *Store) Get(id int) (model.Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, ok := s.todos[id]
	if !ok {
		return model.Todo{}, errors.New("not found")
	}
	return todo, nil
}

func (s *Store) GetAll(includeCompleted bool) []model.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	var result []model.Todo
	for _, t := range s.todos {
		if !includeCompleted && t.Completed {
			continue
		}
		result = append(result, t)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].DueDate.Before(result[j].DueDate)
	})

	return result
}

func (s *Store) Update(id int, updated model.Todo) (model.Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.todos[id]
	if !ok {
		return model.Todo{}, errors.New("not found")
	}

	updated.ID = id
	s.todos[id] = updated
	return updated, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.todos[id]; !ok {
		return errors.New("not found")
	}

	delete(s.todos, id)
	return nil
}
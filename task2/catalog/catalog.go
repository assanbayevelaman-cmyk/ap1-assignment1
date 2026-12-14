package catalog

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book // sorted by ID
	Update(b Book) error
	Delete(id int) error
}

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	books  map[int]Book
	nextID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: make(map[int]Book), nextID: 1}
}

func cloneTags(tags []string) []string {
	if tags == nil {
		return nil
	}
	out := make([]string, len(tags))
	copy(out, tags)
	return out
}

func validate(b Book) error {
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("author must not be empty")
	}
	if b.Year < 1450 || b.Year > 2026 {
		return fmt.Errorf("year must be between 1450 and 2026, got %d", b.Year)
	}
	return nil
}

func (m *MemoryStore) Add(b Book) (int, error) {
	if err := validate(b); err != nil {
		return 0, err
	}
	b.ID = m.nextID
	m.nextID++
	b.Available = true
	b.Tags = cloneTags(b.Tags)
	m.books[b.ID] = b
	return b.ID, nil
}

func (m *MemoryStore) Get(id int) (Book, error) {
	b, ok := m.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	b.Tags = cloneTags(b.Tags)
	return b, nil
}

func (m *MemoryStore) List() []Book {
	out := make([]Book, 0, len(m.books))
	for _, b := range m.books {
		b.Tags = cloneTags(b.Tags)
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (m *MemoryStore) Update(b Book) error {
	if _, ok := m.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	if err := validate(b); err != nil {
		return err
	}
	b.Tags = cloneTags(b.Tags)
	m.books[b.ID] = b
	return nil
}

func (m *MemoryStore) Delete(id int) error {
	if _, ok := m.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(m.books, id)
	return nil
}

func Search(s Store, query string) []Book {
	q := strings.ToLower(query)
	var out []Book
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) {
			out = append(out, b)
			continue
		}
		for _, t := range b.Tags {
			if strings.Contains(strings.ToLower(t), q) {
				out = append(out, b)
				break
			}
		}
	}
	return out
}

func TagIndex(s Store) map[string][]int {
	idx := make(map[string][]int)
	for _, b := range s.List() {
		for _, t := range b.Tags {
			idx[t] = append(idx[t], b.ID)
		}
	}
	for t := range idx {
		sort.Ints(idx[t])
	}
	return idx
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	return s.Update(b)
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available {
		return fmt.Errorf("return: book %d is not borrowed", id)
	}
	b.Available = true
	return s.Update(b)
}

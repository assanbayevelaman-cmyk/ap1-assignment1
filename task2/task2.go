package main

import (
	"errors"
	"fmt"
	"sort"

	"github.com/assanbayevelaman-cmyk/ap1-assignment1/task2/catalog"
)

func printBook(b catalog.Book) {
	fmt.Printf("#%d %s %s %d %s [%s]\n",
		b.ID, b.Title, b.Author, b.Year,
		availableStr(b.Available), joinTags(b.Tags))
}

func availableStr(a bool) string {
	if a {
		return "available"
	}
	return "borrowed"
}

func joinTags(tags []string) string {
	out := ""
	for i, t := range tags {
		if i > 0 {
			out += " "
		}
		out += t
	}
	return out
}

func main() {
	var store catalog.Store = catalog.NewMemoryStore()

	tags := []string{"go", "beginner"}
	adds := []catalog.Book{
		{Title: "The Gopher's Handbook", Author: "A. Gopher", Year: 2026, Tags: tags},
		{Title: "Web Apps with Gin", Author: "D. Coder", Year: 2024, Tags: []string{"go", "web"}},
		{Title: "", Author: "Nobody", Year: 2020},
		{Title: "Concurrency in Practice", Author: "A. Gopher", Year: 2019, Tags: []string{"go", "concurrency"}},
		{Title: "SQL for Everyone", Author: "B. Data", Year: 2021, Tags: []string{"databases"}},
	}
	for _, bk := range adds {
		id, err := store.Add(bk)
		if err != nil {
			fmt.Printf("error: add: %v\n", err)
			continue
		}
		fmt.Printf("added %d %s\n", id, bk.Title)
	}

	tags[0] = "CHANGED"

	fmt.Println("list:")
	for _, b := range store.List() {
		printBook(b)
	}

	fmt.Println(`search "gopher":`)
	for _, b := range catalog.Search(store, "gopher") {
		printBook(b)
	}

	idx := catalog.TagIndex(store)
	keys := make([]string, 0, len(idx))
	for k := range idx {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("tag %s %v\n", k, idx[k])
	}

	fmt.Printf("borrow 2: %v\n", catalog.Borrow(store, 2))
	fmt.Printf("borrow 2: %v\n", catalog.Borrow(store, 2))
	fmt.Printf("return 2: %v\n", catalog.Return(store, 2))
	fmt.Printf("delete 4: %v\n", store.Delete(4))

	_, err := store.Get(4)
	fmt.Printf("get 4: %v | is ErrNotFound: %v\n", err, errors.Is(err, catalog.ErrNotFound))

	fmt.Printf("borrow 9: %v\n", catalog.Borrow(store, 9))

	fmt.Println("final list:")
	for _, b := range store.List() {
		printBook(b)
	}
}

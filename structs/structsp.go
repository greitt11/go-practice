package structs

import "errors"

type Book struct {
	Title  string
	Author string
	Year   int
	Pages  int
}

func oldestBook(books []Book) (Book, error) {
	if len(books) == 0 {
		return Book{}, errors.New("пустой слайс")
	}
	oldest_i, oldest := 0, books[0].Year
	for i, book := range books {
		if book.Year < oldest {
			oldest = book.Year
			oldest_i = i
		}
	}
	return books[oldest_i], nil
}

func totalPages(books []Book) int {
	total := 0
	for _, book := range books {
		total += book.Pages
	}
	return total
}

func booksByAuthor(books []Book) map[string]int {
	m := make(map[string]int)
	for _, book := range books {
		m[book.Author]++
	}
	return m
}

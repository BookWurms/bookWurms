package openlibrary

import (
	"context"
	"reflect"
	"testing"
)

func TestBookNotFound(t *testing.T) {
	const search = "aPjBpb9OIitO64ONg76NU5DG0zIBuf7bh9df87bgh8f9gb8f8f87fg89ghn8hjm"
	books, err := NewClient().Search(context.Background(), search)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(books) != 0 {
		t.Fatalf("Expected no books, got %d", len(books))
	}
}

func TestBookEmpty(t *testing.T) {
	const search = ""
	books, err := NewClient().Search(context.Background(), search)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(books) != 0 {
		t.Fatalf("Expected no books, got %d", len(books))
	}
}

// with real external API call, this test may fail if the API changes or is down
func TestBookExample(t *testing.T) {
	const search = "dune"
	books, err := NewClient().Search(context.Background(), search)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(books) != searchLimit {
		t.Fatalf("Expected %d books, got %d", searchLimit, len(books))
	}
	expected := Book{Key: "/works/OL893414W",
		Title: "Dune", Authors: []string{"Frank Herbert"},
		FirstPublishYear: 1965, CoverID: 11481354}

	if !reflect.DeepEqual(books[0], expected) {
		t.Fatalf("Expected first book to be:\n%+v not:\n%+v", expected, books[0])
	}
}

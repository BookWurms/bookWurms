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
	const duneDescription = "Set on the desert planet Arrakis, Dune is the story of the boy Paul Atreides, heir to a noble family tasked with ruling an inhospitable world where the only thing of value is the \"spice\" melange, a drug capable of extending life and enhancing consciousness. Coveted across the known universe, melange is a prize worth killing for...\r\n\r\nWhen House Atreides is betrayed, the destruction of Paul's family will set the boy on a journey toward a destiny greater than he could ever have imagined. And as he evolves into the mysterious man known as Muad'Dib, he will bring to fruition humankind's most ancient and unattainable dream.\r\n\r\nA stunning blend of adventure and mysticism, environmentalism and politics, Dune won the first Nebula Award, shared the Hugo Award, and formed the basis of what is undoubtedly the grandest epic in science fiction."
	expectedFirstBook := Book{Key: "/works/OL893414W",
		Title: "Dune", Authors: []string{"Frank Herbert"},
		FirstPublishYear: 1965, CoverID: 11481354, EditionCount: 155,
		DescriptionString: duneDescription}

	books, err := NewClient().Search(context.Background(), search)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(books) == 0 {
		t.Fatalf("Expected at least 1 book, got 0")
	}
	if len(books) > searchLimit {
		t.Fatalf("Expected max %d books, got %d books", searchLimit, len(books))
	}

	firstBook := books[0]
	if firstBook.EditionCount > 155 { // avoid test failure if more editions are added
		firstBook.EditionCount = 155
	}
	if !reflect.DeepEqual(firstBook, expectedFirstBook) {
		t.Fatalf("Expected first book to be:\n%+v\nnot:\n%+v\n", expectedFirstBook, firstBook)
	}
}

package models

import (
	"sync"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm/schema"
)

// OutstandingActionItems only feeds the page. If GORM sees it as an
// association, every db.Save(journal) sets journal_id on all of those items.
func TestJournalDisplayOnlyFieldsAreNotAssociations(t *testing.T) {
	s, err := schema.Parse(&Journal{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"OutstandingActionItems", "NextJournal", "PreviousJournal"} {
		if _, ok := s.Relationships.Relations[name]; ok {
			t.Errorf("%s is a GORM relation; tag it gorm:\"-\"", name)
		}
	}
	for _, name := range []string{"ActionItems", "Thankfuls"} {
		if _, ok := s.Relationships.Relations[name]; !ok {
			t.Errorf("%s should stay a relation", name)
		}
	}
}

func guardActionItem(journalID *uuid.UUID) *ActionItem {
	return &ActionItem{Base: &Base{ID: uuid.New()}, JournalID: journalID}
}

func guardThankful(journalID *uuid.UUID) *Thankful {
	return &Thankful{Base: &Base{ID: uuid.New()}, JournalID: journalID}
}

func TestAttachableActionItems(t *testing.T) {
	this, other := uuid.New(), uuid.New()
	orphan, mine, theirs := guardActionItem(nil), guardActionItem(&this), guardActionItem(&other)

	got := AttachableActionItems([]*ActionItem{orphan, mine, theirs}, this)
	if len(got) != 2 || got[0] != orphan || got[1] != mine {
		t.Fatalf("want orphan and own item only, got %d items", len(got))
	}
	if n := len(AttachableActionItems(nil, this)); n != 0 {
		t.Errorf("empty input should give empty output, got %d", n)
	}
}

func TestAttachableThankfuls(t *testing.T) {
	this, other := uuid.New(), uuid.New()
	orphan, mine, theirs := guardThankful(nil), guardThankful(&this), guardThankful(&other)

	got := AttachableThankfuls([]*Thankful{orphan, mine, theirs}, this)
	if len(got) != 2 || got[0] != orphan || got[1] != mine {
		t.Fatalf("want orphan and own thankful only, got %d items", len(got))
	}
	if n := len(AttachableThankfuls(nil, this)); n != 0 {
		t.Errorf("empty input should give empty output, got %d", n)
	}
}

package models

import (
	"journal/internal/logger"
	"journal/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	registerModel(&Journal{})
}

type Journal struct {
	*Base
	Date         *time.Time `gorm:"type:timestamptz;not null" json:"date,omitempty"`
	Entry        string     `gorm:"type:text;not null" json:"entry"`
	BookmarkedAt *time.Time `gorm:"type:timestamptz" json:"bookmarkedAt,omitempty"`

	JournalType   *JournalType `gorm:"not null" json:"journalType,omitempty"`
	JournalTypeID int          `gorm:"type:int;not null" json:"journalTypeId,omitempty"`

	CustomJournalType   *CustomJournalType `gorm:"not null" json:"customJournalType,omitempty"`
	CustomJournalTypeID uuid.UUID          `gorm:"type:uuid" json:"customJournalTypeId,omitempty"`

	Rating   *Rating `gorm:"not null" json:"rating,omitempty"`
	RatingID int     `gorm:"type:int;not null" json:"ratingId,omitempty"`

	ActionItems []*ActionItem `gorm:"foreignKey:JournalID" json:"actionItems,omitempty"`
	Thankfuls   []*Thankful   `gorm:"foreignKey:JournalID" json:"thankfuls,omitempty"`

	IsEncrypted bool `gorm:"type:bool;not null" json:"isEncrypted"`

	// Display only. Without gorm:"-" GORM treats it as an association, and
	// every Save sets journal_id on all of these items.
	OutstandingActionItems []*ActionItem `gorm:"-" json:"outstandingActionItems,omitempty"`
	NextJournal            *Journal      `gorm:"-" json:"nextJournal,omitempty"`
	PreviousJournal        *Journal      `gorm:"-" json:"previousJournal,omitempty"`
}

// JournalMetadata is the typed shape of a Journal's Metadata column.
type JournalMetadata struct {
	// DraftID is the client-generated id of the on-device draft this entry was
	// created from, so a retried create can be recognized as the same entry.
	DraftID string `json:"draftId,omitempty"`
}

func (j *Journal) EncryptEntry() error {
	encrypted, err := utils.Encrypt(j.Entry)
	if err != nil {
		return err
	}

	j.Entry = encrypted
	j.IsEncrypted = true
	return nil
}

func (j *Journal) DecryptEntry() error {
	if !j.IsEncrypted {
		return nil
	}

	decrypted, err := utils.Decrypt(j.Entry)
	if err != nil {
		return err
	}

	j.Entry = decrypted
	return nil
}

func (j *Journal) BeforeSave(tx *gorm.DB) error {
	return j.EncryptEntry()
}

func (j *Journal) AfterSave(tx *gorm.DB) error {
	err := j.DecryptEntry()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	return nil
}

func (j *Journal) AfterFind(tx *gorm.DB) error {
	err := j.DecryptEntry()
	if err != nil {
		logger.Error(err.Error())
		return err
	}
	return nil
}

// AttachableActionItems keeps the items a journal may take: ones with no
// journal yet, or already on this one. An item that belongs to another entry
// is never moved by a save.
func AttachableActionItems(items []*ActionItem, journalID uuid.UUID) []*ActionItem {
	kept := make([]*ActionItem, 0, len(items))
	for _, item := range items {
		if !item.HasJournal() || *item.JournalID == journalID {
			kept = append(kept, item)
		}
	}
	return kept
}

// AttachableThankfuls is AttachableActionItems for thankfuls.
func AttachableThankfuls(items []*Thankful, journalID uuid.UUID) []*Thankful {
	kept := make([]*Thankful, 0, len(items))
	for _, item := range items {
		if !item.HasJournal() || *item.JournalID == journalID {
			kept = append(kept, item)
		}
	}
	return kept
}

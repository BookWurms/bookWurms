package database

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Friendship status values.
const (
	StatusPending  = "pending"
	StatusAccepted = "accepted"
	StatusBlocked  = "blocked" // reserved for later
)

// Errors returned by the friendship functions. Handlers can map them to HTTP codes:
// ErrSelfRequest -> 400, ErrUserNotFound / ErrRequestNotFound / ErrNotFriends -> 404,
// ErrAlreadyExists -> 409.
var (
	ErrSelfRequest     = errors.New("cannot send a friend request to yourself")
	ErrAlreadyExists   = errors.New("friendship or friend request already exists")
	ErrRequestNotFound = errors.New("friend request not found")
	ErrNotFriends      = errors.New("users are not friends")
	ErrUserNotFound    = errors.New("user not found")
)

type Friendship struct {
	ID          uint   `gorm:"primaryKey"`
	RequesterID uint   `gorm:"not null;index;check:chk_no_self_friend,requester_id <> addressee_id"`
	Requester   User   `gorm:"constraint:OnDelete:CASCADE"`
	AddresseeID uint   `gorm:"not null;index"`
	Addressee   User   `gorm:"constraint:OnDelete:CASCADE"`
	Status      string `gorm:"type:varchar(16);not null;default:'pending';check:chk_friendship_status,status IN ('pending','accepted','blocked')"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// MigrateFriendships creates the friendships table, its foreign keys and check
// constraints, plus a unique index so each pair of users has at most one row,
// no matter who sent the request.
func MigrateFriendships(db *gorm.DB) error {
	if err := db.AutoMigrate(&Friendship{}); err != nil {
		return err
	}
	return db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS uniq_friendship_pair
		ON friendships (LEAST(requester_id, addressee_id), GREATEST(requester_id, addressee_id))
	`).Error
}

// findPair returns the row between a and b in either direction, or nil if none exists.
func findPair(tx *gorm.DB, a, b uint) (*Friendship, error) {
	var f Friendship
	err := tx.Where(
		"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
		a, b, b, a,
	).First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// SendFriendRequest creates a pending request from -> to.
// If "to" has already sent a pending request to "from", that request is accepted instead.
func SendFriendRequest(db *gorm.DB, from, to uint) (*Friendship, error) {
	if from == to {
		return nil, ErrSelfRequest
	}

	var result *Friendship
	err := db.Transaction(func(tx *gorm.DB) error {
		existing, err := findPair(tx, from, to)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.Status == StatusPending && existing.RequesterID == to {
				if err := tx.Model(existing).Update("status", StatusAccepted).Error; err != nil {
					return err
				}
				existing.Status = StatusAccepted
				result = existing
				return nil
			}
			return ErrAlreadyExists
		}

		f := Friendship{RequesterID: from, AddresseeID: to, Status: StatusPending}
		if err := tx.Omit("Requester", "Addressee").Create(&f).Error; err != nil {
			switch {
			case errors.Is(err, gorm.ErrDuplicatedKey): // both users sent a request at the same moment
				return ErrAlreadyExists
			case errors.Is(err, gorm.ErrForeignKeyViolated): // "to" does not exist
				return ErrUserNotFound
			}
			return err
		}
		result = &f
		return nil
	})
	return result, err
}

// AcceptFriendRequest accepts a pending request. Only the addressee may accept.
func AcceptFriendRequest(db *gorm.DB, requestID, me uint) error {
	res := db.Model(&Friendship{}).
		Where("id = ? AND addressee_id = ? AND status = ?", requestID, me, StatusPending).
		Update("status", StatusAccepted)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRequestNotFound
	}
	return nil
}

// DeclineFriendRequest deletes a pending request. Only the addressee may decline.
func DeclineFriendRequest(db *gorm.DB, requestID, me uint) error {
	return deletePending(db, "id = ? AND addressee_id = ? AND status = ?", requestID, me)
}

// CancelFriendRequest deletes a pending request. Only the requester may cancel.
func CancelFriendRequest(db *gorm.DB, requestID, me uint) error {
	return deletePending(db, "id = ? AND requester_id = ? AND status = ?", requestID, me)
}

func deletePending(db *gorm.DB, where string, requestID, me uint) error {
	res := db.Where(where, requestID, me, StatusPending).Delete(&Friendship{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRequestNotFound
	}
	return nil
}

// RemoveFriend ends an accepted friendship. Either friend may do this.
func RemoveFriend(db *gorm.DB, me, other uint) error {
	res := db.Where(
		"status = ? AND ((requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?))",
		StatusAccepted, me, other, other, me,
	).Delete(&Friendship{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFriends
	}
	return nil
}

// ListIncomingRequests returns pending requests sent to me, newest first,
// with Requester loaded so the UI can show who sent them.
func ListIncomingRequests(db *gorm.DB, me uint) ([]Friendship, error) {
	var reqs []Friendship
	err := db.Preload("Requester").
		Where("addressee_id = ? AND status = ?", me, StatusPending).
		Order("created_at DESC").
		Find(&reqs).Error
	return reqs, err
}

// ListOutgoingRequests returns pending requests I sent, newest first,
// with Addressee loaded.
func ListOutgoingRequests(db *gorm.DB, me uint) ([]Friendship, error) {
	var reqs []Friendship
	err := db.Preload("Addressee").
		Where("requester_id = ? AND status = ?", me, StatusPending).
		Order("created_at DESC").
		Find(&reqs).Error
	return reqs, err
}

// FriendIDs returns the IDs of all users I am friends with.
func FriendIDs(db *gorm.DB, me uint) ([]uint, error) {
	ids := []uint{}
	err := db.Raw(`
		SELECT CASE WHEN requester_id = ? THEN addressee_id ELSE requester_id END
		FROM friendships
		WHERE status = ? AND (requester_id = ? OR addressee_id = ?)
	`, me, StatusAccepted, me, me).Scan(&ids).Error
	return ids, err
}

// ListFriends returns the full User rows of all my friends.
func ListFriends(db *gorm.DB, me uint) ([]User, error) {
	ids, err := FriendIDs(db, me)
	if err != nil {
		return nil, err
	}
	friends := []User{}
	if len(ids) == 0 {
		return friends, nil
	}
	err = db.Where("id IN ?", ids).Find(&friends).Error
	return friends, err
}

// AreFriends reports whether a and b have an accepted friendship.
// Use this to guard chat and post visibility.
func AreFriends(db *gorm.DB, a, b uint) (bool, error) {
	var count int64
	err := db.Model(&Friendship{}).Where(
		"status = ? AND ((requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?))",
		StatusAccepted, a, b, b, a,
	).Count(&count).Error
	return count > 0, err
}

func CreateSystemFriendship(db *gorm.DB, newUser *User) error {
	if newUser == nil || newUser.ID == 0 {
		return errors.New("invalid user")
	}

	var systemUser User
	if err := db.Where("username = ?", systemUsername).First(&systemUser).Error; err != nil {
		return fmt.Errorf("failed to find system user: %w", err)
	}

	systemFriendship := Friendship{
		RequesterID: systemUser.ID,
		Requester:   systemUser,
		AddresseeID: newUser.ID,
		Addressee:   *newUser,
		Status:      StatusAccepted,
	}

	if err := db.Create(&systemFriendship).Error; err != nil {
		return fmt.Errorf("failed to create system friendship: %w", err)
	}

	return nil
}

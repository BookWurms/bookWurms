type Friendship struct {
    ID          uint   `gorm:"primaryKey"`
    RequesterID uint   `gorm:"not null;index"`
    Requester   User   `gorm:"constraint:OnDelete:CASCADE"`
    AddresseeID uint   `gorm:"not null;index"`
    Addressee   User   `gorm:"constraint:OnDelete:CASCADE"`
    Status      string `gorm:"type:varchar(16);not null;default:'pending'"` // pending | accepted | blocked
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

const (
    StatusPending  = "pending"
    StatusAccepted = "accepted"
)

var (
    ErrSelfRequest   = errors.New("cannot send a friend request to yourself")
    ErrAlreadyExists = errors.New("friendship or request already exists")
    ErrNotFound      = errors.New("friend request not found")
)

// findPair returns the row between a and b in either direction, or nil.
func findPair(tx *gorm.DB, a, b uint) (*Friendship, error) {
    var f Friendship
    err := tx.Where("(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
        a, b, b, a).First(&f).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    return &f, err
}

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
            // The other person already asked us, so treat this as accepting.
            if existing.Status == StatusPending && existing.RequesterID == to {
                existing.Status = StatusAccepted
                result = existing
                return tx.Save(existing).Error
            }
            return ErrAlreadyExists
        }
        f := Friendship{RequesterID: from, AddresseeID: to, Status: StatusPending}
        if err := tx.Create(&f).Error; err != nil {
            if errors.Is(err, gorm.ErrDuplicatedKey) { // two requests sent at the same moment
                return ErrAlreadyExists
            }
            return err
        }
        result = &f
        return nil
    })
    return result, err
}

func AcceptFriendRequest(db *gorm.DB, requestID, me uint) error {
    res := db.Model(&Friendship{}).
        Where("id = ? AND addressee_id = ? AND status = ?", requestID, me, StatusPending).
        Update("status", StatusAccepted)
    if res.Error != nil {
        return res.Error
    }
    if res.RowsAffected == 0 {
        return ErrNotFound
    }
    return nil
}

func DeclineFriendRequest(db *gorm.DB, requestID, me uint) error {
    res := db.Where("id = ? AND addressee_id = ? AND status = ?", requestID, me, StatusPending).
        Delete(&Friendship{})
    if res.Error != nil {
        return res.Error
    }
    if res.RowsAffected == 0 {
        return ErrNotFound
    }
    return nil
}
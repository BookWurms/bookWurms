package maintenance

import (
	"log"
	"time"

	"gorm.io/gorm"
	"src/internal/database"
)

func RunSessionCleanup(db *gorm.DB, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	cleanup := func() {
		deleted, err := database.DeleteExpiredSessions(db)
		if err != nil {
			log.Printf("Session cleanup failed: %v", err)
			return
		}

		if deleted > 0 {
			log.Printf("Session cleanup: deleted %d expired session(s)", deleted)
		}
	}

	/* Immediate cleanup at startup */
	cleanup()

	for {
		/* Wait for value from ticker channel, blocks the loop */
		<-ticker.C

		cleanup()
	}
}

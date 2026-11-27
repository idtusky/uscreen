package license

import "time"

// Token is the signed payload an activation file carries. Its JSON field
// names match Seatkey's license.Token exactly, so envelopes from a seatkeyd
// server and from uscreen's own signing CLI verify with the same struct.
type Token struct {
	LicenseKey   string     `json:"license_key"`
	Product      string     `json:"product"`
	CustomerName string     `json:"customer_name"`
	DeviceID     string     `json:"device_id"`
	SeatsMax     int        `json:"seats_max"`
	SeatsUsed    int        `json:"seats_used"`
	Status       string     `json:"status"`
	IssuedAt     time.Time  `json:"issued_at"`
	ValidUntil   time.Time  `json:"valid_until"`
	LicenseExp   *time.Time `json:"license_expires_at,omitempty"`
	Offline      bool       `json:"offline"`
}

// OnlineGracePeriod is how long a client may keep treating a cached,
// signed online activation as valid without contacting the server again
// (half of Seatkey's 7-day window is plenty for a kiosk that checks at
// startup; match Seatkey's value so tokens are interchangeable).
const OnlineGracePeriod = 7 * 24 * time.Hour

// DefaultOfflineValidity is how long an offline activation file stays valid
// when it does not carry its own expiration (Seatkey's default too: 365
// days, adjustable by the admin there; the offline file's ValidUntil wins
// when set).
const DefaultOfflineValidity = 365 * 24 * time.Hour

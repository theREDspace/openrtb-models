package models

// =================================================================================
// PRIMARY OBJECTS (Contextual to all requests)
// =================================================================================

// BidRequest represents the top-level bid request object.
type BidRequest struct {
	ID     string      `json:"id"`
	Imp    []Imp       `json:"imp"` // Must contain at least one Video impression object
	Site   *Site       `json:"site,omitempty"`
	App    *App        `json:"app,omitempty"`
	Device *Device     `json:"device,omitempty"`
	User   *User       `json:"user,omitempty"`
	AT     int         `json:"at,omitempty"`   // Auction Type: 1=First-Price, 2=Second-Price
	TMax   int         `json:"tmax,omitempty"` // Timeout in milliseconds
	BAdv   []string    `json:"badv,omitempty"` // Blocked advertiser domains
	BCat   []string    `json:"bcat,omitempty"` // Blocked IAB content categories
	Regs   *Regs       `json:"regs,omitempty"`
	Ext    interface{} `json:"ext,omitempty"`
}

// Imp represents a Video impression object (ad slot).
// Note: Only the Video field is included to focus the request.
type Imp struct {
	ID          string      `json:"id"`
	Video       *Video      `json:"video,omitempty"` // The required Video object
	Pmp         *Pmp        `json:"pmp,omitempty"`
	BidFloor    float64     `json:"bidfloor,omitempty"`
	BidFloorCur string      `json:"bidfloorcur,omitempty"` // e.g., "USD"
	Secure      int         `json:"secure,omitempty"`      // 0=Non-secure, 1=Secure HTTP (HTTPS)
	Instl       int         `json:"instl,omitempty"`       // 0=Not interstitial, 1=Interstitial (full-screen)
	TagID       string      `json:"tagid,omitempty"`       // ID of the specific ad placement
	Ext         interface{} `json:"ext,omitempty"`
}

type Pmp struct {
	PrivateAuction int         `json:"private_auction"`
	Deals          []Deal      `json:"deals,omitempty"`
	Ext            interface{} `json:"ext,omitempty"`
}

type Deal struct {
	ID          string      `json:"id"`
	BidFloor    float64     `json:"bidfloor,omitempty"`
	BidFloorCur string      `json:"bidfloorcur,omitempty"`
	Ext         interface{} `json:"ext,omitempty"`
}

// =================================================================================
// VIDEO-SPECIFIC OBJECT
// =================================================================================

// Video represents a video ad impression type (Section 3.2.7).
type Video struct {
	MIMEs          []string    `json:"mimes"`            // REQUIRED: Content MIME types supported (e.g., "video/mp4")
	MinDur         int         `json:"mindur,omitempty"` // Minimum video ad duration in seconds
	MaxDur         int         `json:"maxdur,omitempty"` // Maximum video ad duration in seconds
	Protocols      []int       `json:"protocols"`        // REQUIRED: Supported video protocols (e.g., V1=VAST 1.0, V2=VAST 2.0)
	W              int         `json:"w,omitempty"`
	H              int         `json:"h,omitempty"`
	StartDelay     int         `json:"startdelay,omitempty"`     // Delay before video plays (0=pre-roll)
	Linear         int         `json:"linearity,omitempty"`      // Placement: 1=Linear/In-Stream, 2=Non-Linear/Overlay
	Pos            int         `json:"pos,omitempty"`            // Ad Position: 1=Above the Fold, etc.
	PlaybackMethod []int       `json:"playbackmethod,omitempty"` // 1=Auto-Play Sound On, 2=Auto-Play Sound Off
	Placement      int         `json:"placement,omitempty"`      // 1=In-Stream, 2=In-Banner, 3=In-Article
	Ext            interface{} `json:"ext,omitempty"`
}

// =================================================================================
// CONTEXTUAL SUB-STRUCTS (Truncated for brevity)
// =================================================================================

// Site represents the publisher's website.
type Site struct {
	ID      string      `json:"id,omitempty"`
	Domain  string      `json:"domain,omitempty"`
	Cat     []string    `json:"cat,omitempty"`
	Page    string      `json:"page,omitempty"`
	Content *Content    `json:"content,omitempty"`
	Ext     interface{} `json:"ext,omitempty"`
}

// App represents the publisher's mobile application.
type App struct {
	ID       string      `json:"id,omitempty"`
	Bundle   string      `json:"bundle,omitempty"`
	StoreURL string      `json:"storeurl,omitempty"`
	Content  *Content    `json:"content,omitempty"`
	Ext      interface{} `json:"ext,omitempty"`
}

// Content describes the video content.
type Content struct {
	Title        string      `json:"title,omitempty"`
	URL          string      `json:"url,omitempty"`
	LiveStream   int         `json:"livestream,omitempty"`   // 0=Not live, 1=Live stream
	VideoQuality int         `json:"videoquality,omitempty"` // 1=Low, 2=Medium, 3=High
	Ext          interface{} `json:"ext,omitempty"`
}

// Device represents the device details.
type Device struct {
	UA         string      `json:"ua,omitempty"`
	IP         string      `json:"ip,omitempty"`
	DeviceType int         `json:"devicetype,omitempty"`
	OSV        string      `json:"osv,omitempty"`
	IFA        string      `json:"ifa,omitempty"`
	Geo        *Geo        `json:"geo,omitempty"`
	Ext        interface{} `json:"ext,omitempty"`
	OS         string      `json:"os,omitempty"`
}

// User represents the end-user data.
type User struct {
	ID       string      `json:"id,omitempty"`
	BuyerUID string      `json:"buyeruid,omitempty"`
	Ext      interface{} `json:"ext,omitempty"`
}

// Regs represents regulatory information.
type Regs struct {
	GDPR  int         `json:"gdpr,omitempty"`
	COPPA int         `json:"coppa,omitempty"`
	Ext   interface{} `json:"ext,omitempty"`
}

// Geo represents the geographic location data.
type Geo struct {
	Lat     float64     `json:"lat,omitempty"`
	Lon     float64     `json:"lon,omitempty"`
	Country string      `json:"country,omitempty"`
	City    string      `json:"city,omitempty"`
	Ext     interface{} `json:"ext,omitempty"`
}

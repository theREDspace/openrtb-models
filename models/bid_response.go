package models

// BidResponse represents the top-level bid response object (Section 4.2.1).
// Required: ID, SeatBid array
type BidResponse struct {
	ID         string      `json:"id"`
	SeatBid    []SeatBid   `json:"seatbid"`
	BidID      string      `json:"bidid,omitempty"` // ID of the bid response (optional, but recommended)
	Cur        string      `json:"cur,omitempty"`   // Currency of all bids in the response (e.g., "USD")
	CustomData string      `json:"customdata,omitempty"`
	Nbr        int         `json:"nbr,omitempty"` // No-Bid Reason code (if applicable)
	Ext        interface{} `json:"ext,omitempty"`
}

// SeatBid represents a bid response for a specific buyer seat (Section 4.2.2).
// Required: Bid array
type SeatBid struct {
	Bid   []Bid       `json:"bid"`
	Seat  string      `json:"seat,omitempty"`  // Buyer seat ID (e.g., DSP account ID)
	Group int         `json:"group,omitempty"` // 0=individual impression, 1=all impressions in the request
	Ext   interface{} `json:"ext,omitempty"`
}

// Bid represents an individual bid on a specific impression (Section 4.4).
// Required: ImpID, Price
type Bid struct {
	ID     string      `json:"id"`
	ImpID  string      `json:"impid"`             // ID of the impression object from the BidRequest
	Price  float64     `json:"price"`             // Bid price in CPM (Cost Per Mille)
	AdID   string      `json:"adid,omitempty"`    // ID of the ad in the DSP's system
	NURL   string      `json:"nurl,omitempty"`    // Winning notice URL (fired by the exchange/SSP upon winning)
	AdM    string      `json:"adm,omitempty"`     // Creative markup (HTML, VAST XML, Native JSON)
	AdDom  []string    `json:"adomain,omitempty"` // Advertiser/Brand domain(s)
	Bundle string      `json:"bundle,omitempty"`  // App Bundle ID (if bidding on an App impression)
	H      int         `json:"h,omitempty"`       // Height of the ad creative
	W      int         `json:"w,omitempty"`       // Width of the ad creative
	CATT   []string    `json:"catt,omitempty"`    // Creative ad categories (IAB)
	Ext    interface{} `json:"ext,omitempty"`
}

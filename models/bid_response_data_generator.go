package models

import (
	"fmt"
	"math/rand"
)

func GenerateMockBidResponse(requestID string, impID string, numSeats int) BidResponse {
	// Mock Lists
	adDomains := []string{"bestshoecompany.com", "electronicsdeals.net", "travelagency.com"}
	iabCategories := []string{"IAB9-9", "IAB1-4"} // IAB9-9=Fitness, IAB1-4=Travel

	// Create an array to hold all SeatBid objects
	seatBids := make([]SeatBid, 0, numSeats)

	for i := 0; i < numSeats; i++ {
		// Generate unique data for each seat

		// Vary bid price to simulate competition (e.g., $3.00 to $6.00 + incremental $0.50)
		bidPrice := 3.00 + (rand.Float64() * 3.00) + (float64(i) * 0.5)

		// Mock Ad Markup (VAST XML for a video impression)
		vastXML := fmt.Sprintf(`<VAST version="4.0"><Ad id="%d"><InLine><AdSystem version="1.0">DSP%d</AdSystem><AdTitle>Ad from DSP %d</AdTitle>...</InLine></Ad></VAST>`, i+1, i+1, i+1)

		// Create a single Bid object for this seat
		bid := Bid{
			ID:    generateID(),
			ImpID: impID,                            // Use the Impression ID from the mock request
			Price: float64(int(bidPrice*100)) / 100, // Round to two decimal places
			AdID:  fmt.Sprintf("creative_%d_%s", i+1, generateID()),
			NURL:  fmt.Sprintf("http://mock.ssp.com/win?req=%s&seat=%d&price=${AUCTION_PRICE}", requestID, i+1), // Unique NURL with seat ID
			AdM:   vastXML,
			AdDom: []string{pickRandom(adDomains)},
			H:     480,
			W:     640,
			CATT:  []string{pickRandom(iabCategories)},
			Ext:   map[string]interface{}{"pCTR": rand.Float64() * 0.05, "bid_strategy": "max_conversions"},
		}

		// Create a SeatBid object containing the bid
		seatBid := SeatBid{
			Bid:  []Bid{bid},
			Seat: fmt.Sprintf("dsp_seat_%d", i+1), // Unique seat ID for this DSP
			Ext:  map[string]interface{}{"algo_version": fmt.Sprintf("v3.%d", i+1)},
		}

		seatBids = append(seatBids, seatBid)
	}

	// Create the final BidResponse object
	return BidResponse{
		ID:      requestID,
		SeatBid: seatBids, // Use the generated array
		Cur:     "USD",
		BidID:   generateID(),
		Ext:     map[string]interface{}{"debug_flag": true, "total_seats_in_response": numSeats},
	}
}

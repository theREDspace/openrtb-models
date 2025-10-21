package models

import (
	"fmt"
	"math/rand"
)

func GenerateMockBidRequest(isApp bool) BidRequest {
	// Mock Lists
	osList := []string{"iOS", "Android", "Windows"}
	mimes := []string{"video/mp4", "video/webm", "application/javascript"}
	protocols := []int{2, 3, 5} // VAST 2.0, VAST 3.0, VAST 2.0 Wrapper
	countries := []string{"USA", "CAN", "GBR", "DEU"}
	cities := []string{"New York", "Toronto", "London", "Berlin"}

	// Video Object
	video := &Video{
		MIMEs:      mimes,
		MinDur:     15,
		MaxDur:     30,
		Protocols:  protocols,
		W:          640,
		H:          480,
		StartDelay: 0, // Pre-roll
		Placement:  1, // In-Stream
		Linear:     1, // Linear
	}

	// Device Object
	geo := &Geo{
		Lat:     34.0 + (rand.Float64() * 5),
		Lon:     -118.0 - (rand.Float64() * 5),
		Country: pickRandom(countries),
		City:    pickRandom(cities),
	}
	device := &Device{
		UA:         "Mozilla/5.0 (Mock Agent " + generateID() + ")",
		IP:         fmt.Sprintf("192.168.%d.%d", rand.Intn(256), rand.Intn(256)),
		Geo:        geo,
		DeviceType: 1, // Mobile/Tablet
		OSV:        fmt.Sprintf("17.%d", rand.Intn(4)),
		OS:         pickRandom(osList),
		IFA:        generateID(),
	}

	// User Object
	user := &User{
		ID:       generateID(),
		BuyerUID: generateID(),
	}

	// Context Object (Site or App)
	var site *Site
	var app *App
	if isApp {
		app = &App{
			ID:       generateID(),
			Bundle:   "com.mock.videoplayer",
			StoreURL: "http://appstore.com/" + generateID(),
			Content: &Content{
				Title:        "Live Football Stream",
				LiveStream:   1,
				VideoQuality: 3, // High
			},
		}
	} else {
		site = &Site{
			ID:     generateID(),
			Domain: "sportsstreaming.com",
			Cat:    []string{"IAB17", "IAB17-18"}, // Sports, Soccer
			Page:   "https://sportsstreaming.com/live-match-001",
			Content: &Content{
				Title:        "Highlights: Match Day 10",
				VideoQuality: 2, // Medium
			},
		}
	}

	// Bid Request Object
	return BidRequest{
		ID:   generateID(),
		AT:   1, // First-Price Auction
		TMax: 150,
		Imp: []Imp{{
			ID:          "imp_" + generateID(),
			Video:       video,
			BidFloor:    1.50 + rand.Float64()*3.00, // $1.50 to $4.50 CPM
			BidFloorCur: "USD",
			Secure:      1,
			TagID:       "video_preroll_30s",
		}},
		Site:   site,
		App:    app,
		Device: device,
		User:   user,
		Regs:   &Regs{GDPR: 1}, // GDPR applicable
		BAdv:   []string{"gambling.com", "competitor.net"},
	}
}

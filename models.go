package main

type Attribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type AuctionResult struct {
	AuctionID    int         `json:"auction_id"`
	Attributes   []Attribute `json:"attributes"`
	ReceivedBids []Bid       `json:"received_bids"`
	Winner       *Bid        `json:"winner"`
	StartedAt    int64       `json:"started_at"`
	EndedAt      int64       `json:"ended_at"`
}

type AuctionConfig struct {
	ID        int
	Attrs     int
	TimeoutMS int
	Bidders   []Bidder
	OutDir    string
}

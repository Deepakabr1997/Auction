package main

import (
	"math/rand"
	"time"
)

type Bid struct {
	BidderID string  `json:"bidder_id"`
	Amount   float64 `json:"amount"`
	At       int64   `json:"timestamp"`
}

type Bidder interface {
	ID() string
	PlaceBid(attrs []Attribute) *Bid
}

type RandomBidder struct {
	id     string
	maxBid float64
}

func NewRandomBidder(id string, maxBid float64) *RandomBidder {
	return &RandomBidder{id: id, maxBid: maxBid}
}

func (r *RandomBidder) ID() string {
	return r.id
}

func (r *RandomBidder) PlaceBid(attrs []Attribute) *Bid {
	return &Bid{
		BidderID: r.id,
		Amount:   rand.Float64() * r.maxBid,
		At:       time.Now().UnixNano(),
	}
}

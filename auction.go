package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func RunAuction(cfg AuctionConfig, memMgr *MemoryManager) error {

	// rough memory estimate calculation
	estimatedBytes := int64(cfg.Attrs * len(cfg.Bidders) * 100)
	memMgr.TryAcquire(estimatedBytes)
	defer memMgr.Release(estimatedBytes)

	// Generate 20 string attributes
	attrs := make([]Attribute, cfg.Attrs)
	for i := 0; i < cfg.Attrs; i++ {
		attrs[i] = Attribute{
			Name:  fmt.Sprintf("Attr%d", i+1),
			Value: fmt.Sprintf("Value%d", rand.Intn(1000)),
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.TimeoutMS)*time.Millisecond)
	defer cancel()

	bidsCh := make(chan *Bid, len(cfg.Bidders))
	var bwg sync.WaitGroup
	bwg.Add(len(cfg.Bidders))

	for _, bd := range cfg.Bidders {
		bidder := bd
		go func(b Bidder) {
			defer bwg.Done()
			//time delay to simulate a real auction in bidding
			delay := time.Duration(rand.Intn(cfg.TimeoutMS)) * time.Millisecond
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
				bidsCh <- b.PlaceBid(attrs)
			}
		}(bidder)
	}

	go func() {
		bwg.Wait()
		close(bidsCh)
	}()

	var collected []Bid
	for b := range bidsCh {
		if b != nil {
			collected = append(collected, *b)
		}
	}

	var winner *Bid
	for i := range collected {
		b := &collected[i]
		if winner == nil || b.Amount > winner.Amount {
			winner = b
		}
	}

	result := AuctionResult{
		AuctionID:    cfg.ID,
		Attributes:   attrs,
		ReceivedBids: collected,
		Winner:       winner,
		StartedAt:    time.Now().UnixNano(),
		EndedAt:      time.Now().UnixNano(),
	}

	file := filepath.Join(cfg.OutDir, fmt.Sprintf("auction_%02d.json", cfg.ID))
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		return err
	}

	log.Printf("Auction %d finished, winner: %v, bids: %d", cfg.ID, winner, len(collected))
	return nil
}

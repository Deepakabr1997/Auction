package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	auctionCount := 40
	biddersPerAuction := 100
	attrsPerAuction := 20
	timeout := 200 * time.Millisecond
	vcpus := runtime.NumCPU()
	ramMB := 512
	outDir := "./outputs"

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("failed to create output dir: %v", err)
	}

	runtime.GOMAXPROCS(vcpus)
	log.Printf("GOMAXPROCS set to %d", vcpus)

	memMgr := NewMemoryManager(ramMB)
	var wg sync.WaitGroup
	var startUnix int64
	var startOnce sync.Once

	//creating 40 auctions
	wg.Add(auctionCount)
	for i := 0; i < auctionCount; i++ {
		go func(aid int) {
			defer wg.Done()

			//getting the first start time of first action once -> else other goroutines will overwrite
			startOnce.Do(func() {
				atomic.StoreInt64(&startUnix, time.Now().UnixNano())
			})

			// generating bidders
			bidders := make([]Bidder, biddersPerAuction)
			for j := 0; j < biddersPerAuction; j++ {
				bidders[j] = NewRandomBidder(fmt.Sprintf("B%02d-%02d", aid, j+1), 1000.0+float64(j%200))
			}

			cfg := AuctionConfig{
				ID:        aid + 1,
				Attrs:     attrsPerAuction,
				TimeoutMS: int(timeout.Milliseconds()),
				Bidders:   bidders,
				OutDir:    outDir,
			}

			if err := RunAuction(cfg, memMgr); err != nil {
				log.Printf("auction %d failed: %v", aid+1, err)
			}
		}(i)
	}

	wg.Wait()
	endUnix := float64(time.Now().UnixNano()) / 1e9
	startTime := float64(atomic.LoadInt64(&startUnix)) / 1e9

	log.Printf("Startime: %.3f", startTime)
	log.Printf("Endtime: %.3f", endUnix)

	log.Printf("All auctions completed. Total duration: %.3fs", endUnix-startTime)
}

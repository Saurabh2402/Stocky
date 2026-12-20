package price

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Saurabh2402/Stocky/store"
)

// Run fetches prices right away and then on every tick until ctx is cancelled.
func Run(ctx context.Context, feed Feed, st *store.Store, every time.Duration) {
	refresh(ctx, feed, st)

	t := time.NewTicker(every)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			refresh(ctx, feed, st)
		}
	}
}

func refresh(ctx context.Context, feed Feed, st *store.Store) {
	symbols, err := st.Symbols(ctx)
	if err != nil {
		log.Errorf("price refresh: %v", err)
		return
	}

	saved := 0
	for _, sym := range symbols {
		p, err := feed.Price(ctx, sym)
		if err != nil {
			// keep the previous price, the next tick tries again
			log.WithField("symbol", sym).Warnf("fetch price: %v", err)
			continue
		}
		if err := st.SavePrice(ctx, sym, p); err != nil {
			log.Errorf("%v", err)
			continue
		}
		saved++
	}
	log.WithFields(log.Fields{"saved": saved, "total": len(symbols)}).Info("prices refreshed")
}

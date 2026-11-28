package progress

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gokrazy/internal/humanize"
)

var bytesTransferred atomic.Uint64

func Reset() uint64 {
	return bytesTransferred.Swap(0)
}

type Writer struct{}

func (w Writer) Write(p []byte) (n int, err error) {
	bytesTransferred.Add(uint64(len(p)))
	return len(p), nil
}

type Reporter struct {
	total atomic.Uint64

	mu     sync.Mutex
	status string
}

func (p *Reporter) SetStatus(status string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status = status
}

func (p *Reporter) SetTotal(total uint64) {
	p.total.Store(total)
}

func (p *Reporter) getStatus() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.status
}

func (p *Reporter) Report(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	last := bytesTransferred.Load()
	for {
		select {
		case <-ticker.C:
			transferred := bytesTransferred.Load()
			if transferred < last {
				// transferred was reset
				last = 0
			}
			bytesPerS := transferred - last
			last = transferred
			rate := humanize.BPS(bytesPerS)
			status := rate
			if total := p.total.Load(); total > 0 {
				pct := float64(transferred) / float64(total) * 100
				status = fmt.Sprintf("%02.2f%% of %s, uploading at %s",
					pct,
					humanize.Bytes(total),
					rate)
			}
			fmt.Printf("\r[%s] %s                 ", p.getStatus(), status)
		case <-ctx.Done():
			return
		}
	}
}

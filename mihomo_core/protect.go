package main

// Original Haiwaihai.box adapter code, GPL-3.0-or-later.
// Outbound sockets need to leave through the physical network rather than the
// VPN TUN. ArkTS supplies VpnConnection.protect(fd); this coordinator passes
// the descriptor to that callback and waits briefly for the acknowledgement.

import (
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/metacubex/mihomo/component/dialer"
	"github.com/metacubex/mihomo/log"
)

type descriptorProtector struct {
	guard    sync.Mutex
	waiters  map[int64]chan struct{}
	nextID   atomic.Int64
	callback func(id int64, fd int64)
}

var fdProtection = &descriptorProtector{waiters: make(map[int64]chan struct{})}

func (p *descriptorProtector) begin(callback func(id int64, fd int64)) {
	p.guard.Lock()
	p.callback = callback
	p.guard.Unlock()

	dialer.DefaultSocketHook = func(network, address string, raw syscall.RawConn) error {
		return raw.Control(func(fd uintptr) {
			id := p.nextID.Add(1)
			done := make(chan struct{}, 1)
			p.guard.Lock()
			p.waiters[id] = done
			notify := p.callback
			p.guard.Unlock()

			if notify != nil {
				notify(id, int64(fd))
			}
			timer := time.NewTimer(5 * time.Second)
			select {
			case <-done:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
			case <-timer.C:
				log.Warnln("[protect] waiting for VPN socket protection timed out: fd=%d id=%d", fd, id)
			}
			p.guard.Lock()
			delete(p.waiters, id)
			p.guard.Unlock()
		})
	}
}

func (p *descriptorProtector) end() {
	dialer.DefaultSocketHook = nil
	p.guard.Lock()
	p.callback = nil
	for id, done := range p.waiters {
		select {
		case done <- struct{}{}:
		default:
		}
		delete(p.waiters, id)
	}
	p.guard.Unlock()
}

func NotifyProtected(id int64) {
	fdProtection.guard.Lock()
	done, found := fdProtection.waiters[id]
	fdProtection.guard.Unlock()
	if found {
		select {
		case done <- struct{}{}:
		default:
		}
	}
}

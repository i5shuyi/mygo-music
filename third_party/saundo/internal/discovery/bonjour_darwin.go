// Use mDNSResponder's interface-aware cache. Raw multicast queries may
// follow a VPN's default route and miss the Mac's actual AirPlay network.
package discovery

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/hashicorp/mdns"
	"golang.org/x/sys/unix"
)

type instance struct {
	index                 uint32
	name, service, domain string
}
type browseResult struct{ seen map[instance]bool }
type resolveResult struct {
	entry *mdns.ServiceEntry
	done  bool
}

var bonjour struct {
	once              sync.Once
	err               error
	browse            func(*uintptr, uint32, uint32, string, string, uintptr, uintptr) int32
	resolve           func(*uintptr, uint32, uint32, string, string, string, uintptr, uintptr) int32
	fd                func(uintptr) int32
	process           func(uintptr) int32
	close             func(uintptr)
	browsed, resolved uintptr
	serial            atomic.Uintptr
	requests          sync.Map
}

func init() { mdnsQuery = queryBonjour }
func initBonjour() {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		bonjour.err = err
		return
	}
	purego.RegisterLibFunc(&bonjour.browse, lib, "DNSServiceBrowse")
	purego.RegisterLibFunc(&bonjour.resolve, lib, "DNSServiceResolve")
	purego.RegisterLibFunc(&bonjour.fd, lib, "DNSServiceRefSockFD")
	purego.RegisterLibFunc(&bonjour.process, lib, "DNSServiceProcessResult")
	purego.RegisterLibFunc(&bonjour.close, lib, "DNSServiceRefDeallocate")
	bonjour.browsed = purego.NewCallback(func(ref uintptr, flags, index uint32, code int32, name, service, domain *byte, token uintptr) {
		r, ok := bonjour.requests.Load(token)
		if !ok || code != 0 {
			return
		}
		i := instance{index, unix.BytePtrToString(name), unix.BytePtrToString(service), unix.BytePtrToString(domain)}
		if flags&2 != 0 {
			r.(*browseResult).seen[i] = true
		} else {
			delete(r.(*browseResult).seen, i)
		}
	})
	bonjour.resolved = purego.NewCallback(func(ref uintptr, flags, index uint32, code int32, fullname, host *byte, port, length uint16, txt *byte, token uintptr) {
		r, ok := bonjour.requests.Load(token)
		if !ok {
			return
		}
		result := r.(*resolveResult)
		result.done = true
		if code != 0 {
			return
		}
		e := &mdns.ServiceEntry{Name: unix.BytePtrToString(fullname), Host: unix.BytePtrToString(host), Port: int(binary.BigEndian.Uint16(unsafe.Slice((*byte)(unsafe.Pointer(&port)), 2)))}
		for raw := unsafe.Slice(txt, int(length)); len(raw) > 0; {
			n := int(raw[0])
			raw = raw[1:]
			if n > len(raw) {
				return
			}
			e.InfoFields = append(e.InfoFields, string(raw[:n]))
			raw = raw[n:]
		}
		result.entry = e
	})
}

func pollBonjour(ref uintptr, until time.Time, done func() bool) {
	fd := bonjour.fd(ref)
	if fd < 0 {
		return
	}
	fds := []unix.PollFd{{Fd: fd, Events: unix.POLLIN}}
	for !done() {
		remain := time.Until(until)
		if remain <= 0 {
			return
		}
		n, err := unix.Poll(fds, int(remain.Milliseconds())+1)
		if err == unix.EINTR {
			continue
		}
		if n == 0 || err != nil || fds[0].Revents&unix.POLLIN == 0 || bonjour.process(ref) != 0 {
			return
		}
	}
}

func queryBonjour(p *mdns.QueryParam) error {
	bonjour.once.Do(initBonjour)
	if bonjour.err != nil {
		return mdns.Query(p)
	}
	until := time.Now().Add(p.Timeout)
	r := &browseResult{seen: map[instance]bool{}}
	token := bonjour.serial.Add(1)
	bonjour.requests.Store(token, r)
	defer bonjour.requests.Delete(token)
	var ref uintptr
	if code := bonjour.browse(&ref, 0, 0, p.Service, p.Domain, bonjour.browsed, token); code != 0 {
		return fmt.Errorf("Bonjour browse: %d", code)
	}
	defer bonjour.close(ref)
	pollBonjour(ref, time.Now().Add(p.Timeout/2), func() bool { return false })
	var workers sync.WaitGroup
	for i := range r.seen {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if e := resolveBonjour(i, until); e != nil {
				p.Entries <- e
			}
		}()
	}
	workers.Wait()
	return nil
}
func resolveBonjour(i instance, until time.Time) *mdns.ServiceEntry {
	r := new(resolveResult)
	token := bonjour.serial.Add(1)
	bonjour.requests.Store(token, r)
	defer bonjour.requests.Delete(token)
	var ref uintptr
	if bonjour.resolve(&ref, 0, i.index, i.name, i.service, i.domain, bonjour.resolved, token) != 0 {
		return nil
	}
	defer bonjour.close(ref)
	pollBonjour(ref, until, func() bool { return r.done })
	if r.entry == nil {
		return nil
	}
	ctx, cancel := context.WithDeadline(context.Background(), until)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", r.entry.Host)
	if err != nil || len(ips) == 0 {
		return nil
	}
	r.entry.AddrV4 = ips[0]
	return r.entry
}

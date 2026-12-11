package outbound

import (
	"container/list"
	"net/http"
	"sync"
)

const maxCachedProxyTransports = 64

type cachedProxyTransport struct {
	key       string
	transport *http.Transport
}

var proxyTransportCache = struct {
	mu      sync.Mutex
	order   *list.List
	entries map[string]*list.Element
}{
	order:   list.New(),
	entries: make(map[string]*list.Element),
}

// getOrCreateOutboundTransportWithProxy reuses a bounded LRU pool of proxy
// http.Transports keyed by normalized proxy URL so proxied channels keep
// TCP/TLS keep-alive connections without leaking unbounded idle pools.
func getOrCreateOutboundTransportWithProxy(proxyURL string) *http.Transport {
	parsed, err := ValidateProxyURL(proxyURL)
	if err != nil || parsed == nil {
		return nil
	}
	key := parsed.String()

	proxyTransportCache.mu.Lock()
	if elem, ok := proxyTransportCache.entries[key]; ok {
		proxyTransportCache.order.MoveToFront(elem)
		transport := elem.Value.(*cachedProxyTransport).transport
		proxyTransportCache.mu.Unlock()
		return transport
	}
	proxyTransportCache.mu.Unlock()

	created := newOutboundTransportWithProxy(key)
	if created == nil {
		return nil
	}

	var evicted *http.Transport
	proxyTransportCache.mu.Lock()
	if elem, ok := proxyTransportCache.entries[key]; ok {
		proxyTransportCache.order.MoveToFront(elem)
		existing := elem.Value.(*cachedProxyTransport).transport
		proxyTransportCache.mu.Unlock()
		created.CloseIdleConnections()
		return existing
	}
	elem := proxyTransportCache.order.PushFront(&cachedProxyTransport{key: key, transport: created})
	proxyTransportCache.entries[key] = elem
	if proxyTransportCache.order.Len() > maxCachedProxyTransports {
		oldest := proxyTransportCache.order.Back()
		if oldest != nil {
			proxyTransportCache.order.Remove(oldest)
			item := oldest.Value.(*cachedProxyTransport)
			delete(proxyTransportCache.entries, item.key)
			evicted = item.transport
		}
	}
	proxyTransportCache.mu.Unlock()

	if evicted != nil {
		evicted.CloseIdleConnections()
	}
	return created
}

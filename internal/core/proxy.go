package core

import "sync"

// ProxyPool holds a rotating list of proxy URLs.
// Plugins opt in by calling Proxies.Next() inside their Scrape() implementation.
// The pool is nil if no proxies are configured — plugins must nil-check before use.
type ProxyPool struct {
	proxies []string
	mu      sync.Mutex
	idx     int
}

// Next returns the next proxy URL in round-robin order.
// Callers must nil-check the ProxyPool before calling Next.
func (p *ProxyPool) Next() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	proxy := p.proxies[p.idx%len(p.proxies)]
	p.idx++
	return proxy
}

// Proxies is the global proxy pool. Nil if no proxies are configured.
var Proxies *ProxyPool

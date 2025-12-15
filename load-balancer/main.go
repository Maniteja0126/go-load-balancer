package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type Server interface {
	Address() string
	IsAlive() bool
	Serve(rw http.ResponseWriter, r *http.Request)
}

type simpleServer struct {
	addr  string
	proxy *httputil.ReverseProxy
	alive bool
	mu    sync.RWMutex
}

type LoadBalancer struct {
	port            string
	roundRobinCount uint64
	servers         []Server
}

func NewLoadBalancer(port string, servers []Server) *LoadBalancer {

	return &LoadBalancer{
		port:            port,
		roundRobinCount: 0,
		servers:         servers,
	}
}

func newSimpleServer(addr string) *simpleServer {
	serverUrl, err := url.Parse(addr)

	handleErr(err)

	proxy := httputil.NewSingleHostReverseProxy(serverUrl)
	proxy.Transport = &http.Transport{
		ResponseHeaderTimeout: 2 * time.Second,
	}

	return &simpleServer{
		addr:  addr,
		proxy: proxy,
		alive: true,
	}
}

func (s *simpleServer) Address() string {
	return s.addr
}

func (s *simpleServer) IsAlive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.alive
}

func (s *simpleServer) setAlive(status bool) {
	s.mu.Lock()
	s.alive = status
	s.mu.Unlock()
}

func (s *simpleServer) Serve(rw http.ResponseWriter, r *http.Request) {
	s.proxy.ServeHTTP(rw, r)
}

func (lb *LoadBalancer) getNextAvailableServer() Server {
	total := len(lb.servers)

	for i := 0; i < total; i++ {
		idx := atomic.AddUint64(&lb.roundRobinCount, 1)
		server := lb.servers[idx%uint64(total)]

		if server.IsAlive() {
			return server
		}
	}

	return nil
}

func (s *simpleServer) checkHealth() {
	client := http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get(s.addr + "/health")
	if err != nil {
		s.setAlive(false)
		return
	}

	defer resp.Body.Close()

	s.setAlive(resp.StatusCode == http.StatusOK)
}

func healthCheck(servers []Server, interval time.Duration) {
	ticker := time.NewTicker(interval)

	for range ticker.C {
		for _, server := range servers {
			if s, ok := server.(*simpleServer); ok {
				s.checkHealth()
			}
		}
	}
}

func (lb *LoadBalancer) serveProxy(rw http.ResponseWriter, r *http.Request) {
	targetServer := lb.getNextAvailableServer()

	if targetServer == nil {
		http.Error(rw, "No health backends", http.StatusServiceUnavailable)
		return
	}

	fmt.Printf("forwarding request to address %q\n", targetServer.Address())
	targetServer.Serve(rw, r)

}

func handleErr(err error) {
	if err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
}

func main() {
	servers := []Server{
		newSimpleServer("http://localhost:8080"),
		newSimpleServer("http://localhost:8081"),
	}

	lb := NewLoadBalancer("9000", servers)

	go healthCheck(servers, 5*time.Second)

	handleRedirect := func(rw http.ResponseWriter, r *http.Request) {
		lb.serveProxy(rw, r)
	}
	http.HandleFunc("/", handleRedirect)

	fmt.Printf("Servering requests at 'localhost:%s'\n", lb.port)

	http.ListenAndServe(":"+lb.port, nil)
}

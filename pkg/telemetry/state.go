// Package telemetry keeps bounded, process-local operational statistics.
package telemetry

import (
	"fmt"
	"log"
	"sync"
	"time"
)

const HistorySize = 256

type Counts struct {
	Detected uint64 `json:"detected"`
	Requests uint64 `json:"requests"`
	Succeeded uint64 `json:"succeeded"`
	Failed uint64 `json:"failed"`
	Repeated uint64 `json:"repeated_in_recent_window"`
	SkippedLines uint64 `json:"skipped_lines"`
}

type Event struct {
	IP string `json:"ip"`
	Time time.Time `json:"time"`
	Reason string `json:"reason"`
	Source string `json:"source"`
}

type Source struct {
	Counts
	LastSuccess time.Time `json:"last_success,omitempty"`
	LastError time.Time `json:"last_error,omitempty"`
	Error string `json:"error,omitempty"`
	Errors uint64 `json:"errors"`
	Healthy bool `json:"healthy"`
	lastLogged time.Time
	suppressed uint64
}

type Snapshot struct {
	Since time.Time `json:"since"`
	TakenAt time.Time `json:"taken_at"`
	UptimeSeconds int64 `json:"uptime_seconds"`
	Counts Counts `json:"counts"`
	Sources map[string]Source `json:"sources"`
	Recent []Event `json:"recent_bans"`
	Period string `json:"period"`
}

type Store struct {
	mu sync.Mutex
	since time.Time
	counts Counts
	sources map[string]*Source
	ring [HistorySize]Event
	next, size int
}

func New() *Store { return &Store{since: time.Now(), sources: make(map[string]*Source)} }
var Default = New()

// Keys come from configured sources, never from untrusted IPs or request URLs.
func (s *Store) source(key string) *Source {
	p := s.sources[key]
	if p == nil { p = &Source{}; s.sources[key] = p }
	return p
}

func (s *Store) Detect(key string) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.counts.Detected++; s.source(key).Detected++
}

func (s *Store) Skip(key string) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.counts.SkippedLines++; s.source(key).SkippedLines++
}

func (s *Store) Result(ip, reason, key string, err error) {
	s.mu.Lock()
	p := s.source(key)
	s.counts.Requests++; p.Requests++
	if err != nil { s.counts.Failed++; p.Failed++; s.mu.Unlock(); s.Health("firewall", err); return }
	s.counts.Succeeded++; p.Succeeded++
	for i := 0; i < s.size; i++ {
		if s.ring[i].IP == ip { s.counts.Repeated++; p.Repeated++; break }
	}
	s.ring[s.next] = Event{ip, time.Now(), reason, key}
	s.next = (s.next+1)%HistorySize
	if s.size < HistorySize { s.size++ }
	s.mu.Unlock()
	s.Health("firewall", nil)
}

// Health logs transitions immediately, and repeated failures at most hourly.
// Full error strings are bounded; callers must not include secrets or log bodies.
func (s *Store) Health(key string, err error) {
	s.mu.Lock()
	p := s.source(key)
	now := time.Now()
	var message string
	if err == nil {
		if p.Error != "" { message = fmt.Sprintf("source %s recovered (suppressed=%d)", key, p.suppressed) }
		p.Healthy = true; p.LastSuccess = now; p.Error = ""; p.suppressed = 0
	} else {
		value := err.Error(); if len(value)>512 { value = value[:512] }
		p.Errors++; p.LastError = now; p.Healthy = false
		if p.Error != value || now.Sub(p.lastLogged)>=time.Hour {
			message = fmt.Sprintf("source %s: %s (suppressed=%d)", key, value, p.suppressed)
			p.lastLogged = now; p.suppressed = 0
		} else { p.suppressed++ }
		p.Error = value
	}
	s.mu.Unlock()
	if message != "" { log.Print(message) }
}

func (s *Store) Forget(key string) { s.mu.Lock(); delete(s.sources,key); s.mu.Unlock() }

func (s *Store) Snapshot() Snapshot {
	s.mu.Lock(); defer s.mu.Unlock()
	now := time.Now()
	r := Snapshot{Since:s.since,TakenAt:now,UptimeSeconds:int64(now.Sub(s.since).Seconds()),Counts:s.counts, Sources:make(map[string]Source,len(s.sources)), Period:"process lifetime; recent window: last 256 successful operations"}
	for k,v := range s.sources { r.Sources[k] = *v }
	for i:=0;i<s.size;i++ { r.Recent=append(r.Recent,s.ring[(s.next-s.size+i+HistorySize)%HistorySize]) }
	return r
}

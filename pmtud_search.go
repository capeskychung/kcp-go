package kcp

// pmtuSearch tracks the result of individually acknowledged, padded datagrams.
// Sizes are UDP payload sizes. A candidate is only raised after an explicit
// acknowledgement; repeated loss reduces the search ceiling.
type pmtuSearch struct {
	confirmed int
	ceiling   int
	candidate int
	attempts  int
	token     uint64
	inFlight  bool
}

const pmtuProbeAttempts = 3

func newPMTUSearch(base, maximum int) pmtuSearch {
	if maximum < base {
		maximum = base
	}
	return pmtuSearch{confirmed: base, ceiling: maximum}
}

// next returns the current candidate, or zero after the search has converged.
func (p *pmtuSearch) next() int {
	if p.candidate == 0 && p.confirmed < p.ceiling {
		p.candidate = p.confirmed + (p.ceiling-p.confirmed+1)/2
		p.attempts = 0
	}
	return p.candidate
}

// sent records a transmission of the current candidate.
func (p *pmtuSearch) sent(token uint64) bool {
	if p.candidate == 0 || p.inFlight || token == 0 {
		return false
	}
	p.attempts++
	p.token = token
	p.inFlight = true
	return true
}

// acknowledged ignores stale or unsolicited acknowledgements.
func (p *pmtuSearch) acknowledged(size int, token uint64) bool {
	if !p.inFlight || token != p.token || size != p.candidate {
		return false
	}
	p.confirmed = p.candidate
	p.candidate = 0
	p.attempts = 0
	p.inFlight = false
	p.token = 0
	return true
}

// lost records a timeout. Only after several attempts is the ceiling lowered.
func (p *pmtuSearch) lost(token uint64) {
	if !p.inFlight || token != p.token {
		return
	}
	p.inFlight = false
	p.token = 0
	if p.attempts >= pmtuProbeAttempts {
		p.ceiling = p.candidate - 1
		p.candidate = 0
		p.attempts = 0
	}
}

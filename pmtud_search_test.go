package kcp

import "testing"

func TestPMTUSearch(t *testing.T) {
	p := newPMTUSearch(1200, 1472)
	for p.next() != 0 {
		size := p.next()
		p.sent(1)
		if size <= 1400 {
			if !p.acknowledged(size, 1) {
				t.Fatal("valid acknowledgement rejected")
			}
		} else {
			for i := 1; i < pmtuProbeAttempts; i++ {
				p.lost(1)
				p.sent(1)
			}
			p.lost(1)
		}
	}
	if p.confirmed != 1400 {
		t.Fatalf("confirmed = %d, want 1400", p.confirmed)
	}
}

func TestPMTUSearchRejectsUnexpectedAcknowledgement(t *testing.T) {
	p := newPMTUSearch(1200, 1472)
	size := p.next()
	if p.acknowledged(size, 1) {
		t.Fatal("accepted acknowledgement before send")
	}
	p.sent(1)
	if p.acknowledged(size-1, 1) {
		t.Fatal("accepted wrong size")
	}
	if p.confirmed != 1200 {
		t.Fatal("unexpected MTU increase")
	}
}

func TestPMTUSearchIgnoresStaleProbe(t *testing.T) {
	p := newPMTUSearch(1200, 1472)
	size := p.next()
	if !p.sent(1) {
		t.Fatal("first probe rejected")
	}
	p.lost(1)
	if !p.sent(2) {
		t.Fatal("retry rejected")
	}
	p.lost(1)
	if p.acknowledged(size, 1) {
		t.Fatal("accepted stale acknowledgement")
	}
	if !p.acknowledged(size, 2) {
		t.Fatal("rejected current acknowledgement")
	}
}

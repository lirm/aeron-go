package client

import (
	"testing"

	"github.com/lirm/aeron-go/aeron"
)

// A new leader event closes the ingress publication of the old leader; the
// member must forget it, otherwise a later return of leadership to that member reuses a closed
// publication that never connects and the client cannot reconnect.
func TestDropIngressForgetsMemberPublication(t *testing.T) {
	var closed []*aeron.Publication
	saved := closePublication
	closePublication = func(p *aeron.Publication) error { closed = append(closed, p); return nil }
	defer func() { closePublication = saved }()

	p1, p2 := new(aeron.Publication), new(aeron.Publication)
	ac := &AeronCluster{memberByIdMap: map[int32]*memberIngress{
		0: {memberId: 0, endpoint: "a:9000"},
		1: {memberId: 1, endpoint: "b:9000", publication: p1},
		2: {memberId: 2, endpoint: "c:9000", publication: p2},
	}}
	ac.ingressPub = p1

	ac.dropIngressPub()

	if ac.ingressPub != nil {
		t.Fatal("ingress publication kept")
	}
	if ac.memberByIdMap[1].publication != nil {
		t.Fatal("member 1 still holds the closed publication")
	}
	if ac.memberByIdMap[2].publication != p2 {
		t.Fatal("member 2 publication changed")
	}
	if len(closed) != 1 || closed[0] != p1 {
		t.Fatalf("closed %v, want only p1", closed)
	}
}

// A publication to a new leader is not connected at once; the session is not given up until the
// grace period after the new leader event ends.
func TestIngressLost(t *testing.T) {
	for _, c := range []struct {
		connected  bool
		now, until int64
		want       bool
	}{
		{true, 100, 0, false},
		{true, 100, 200, false},
		{false, 100, 200, false},
		{false, 200, 200, true},
		{false, 300, 0, true},
	} {
		if got := ingressLost(c.connected, c.now, c.until); got != c.want {
			t.Errorf("ingressLost(%v, %d, %d) = %v, want %v", c.connected, c.now, c.until, got, c.want)
		}
	}
}

func TestUsable(t *testing.T) {
	if usable(nil) {
		t.Fatal("nil publication usable")
	}
	if !usable(new(aeron.Publication)) {
		t.Fatal("open publication not usable")
	}
}

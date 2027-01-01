package rules

import (
	"testing"
	"time"
	"uuid"
)

var now = time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)

func TestCanPostpone(t *testing.T) {
	for _, c := range []struct {
		delays, days int
		want         bool
	}{{0, 8, true}, {0, 9, false}, {1, 4, true}, {1, 5, false}, {3, 1, true}, {3, 2, false}, {4, 1, false}, {70, 1, false}, {0, 0, false}, {0, -1, false}} {
		if got := CanPostpone(now, now.AddDate(0, 0, c.days), c.delays); got != c.want {
			t.Errorf("after %d delays, %d days: %v", c.delays, c.days, got)
		}
	}
	if CanPostpone(now, now.Add(time.Second), 4) {
		t.Error("a fifth delay of one second")
	}
}

func TestCanAssign(t *testing.T) {
	ana, bob, cid := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	for _, c := range []struct {
		name    string
		to      uuid.UUID
		givenBy *uuid.UUID
		want    bool
	}{{"first pass", bob, nil, true}, {"to herself", ana, nil, false}, {"back to who gave it", bob, &bob, false}, {"on to a third", cid, &bob, true}} {
		if got := CanAssign(ana, c.to, c.givenBy); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestCanComplete(t *testing.T) {
	if CanComplete(now, now.Add(59*time.Second)) || !CanComplete(now, now.Add(time.Minute)) {
		t.Error("the minute's edge")
	}
}
